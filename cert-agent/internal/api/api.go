package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

const (
	baseURL = "https://enroll.sprutdock.com"

	// A cold Windows start can take longer than 20 seconds to complete the first request.
	// Retrying is safe because every operation carries a stable request ID.
	requestTimeout  = 60 * time.Second
	requestAttempts = 2
)

type Client struct {
	baseURL string
	timeout time.Duration
}

type EnrollmentResult struct {
	RequestID        string `json:"request_id"`
	Status           string `json:"status"`
	DeviceID         string `json:"device_id"`
	CertificateChain string `json:"certificate_chain"`
}

type RenewalResult struct {
	RequestID        string `json:"request_id"`
	Serial           string `json:"serial"`
	CertificateChain string `json:"certificate_chain"`
}

func NewClient() *Client {
	return &Client{baseURL: baseURL, timeout: requestTimeout}
}

func (client *Client) post(path string, body any, certificate *tls.Certificate, result any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	transport := &http.Transport{
		Proxy:           nil,
		DialContext:     dialWithDNSRetry(&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}),
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	if certificate != nil {
		transport.TLSClientConfig.Certificates = []tls.Certificate{*certificate}
	}
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   client.timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	var lastErr error
	for attempt := 0; attempt < requestAttempts; attempt++ {
		request, err := http.NewRequest(http.MethodPost, client.baseURL+path, bytes.NewReader(data))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := httpClient.Do(request)
		if err != nil {
			lastErr = err
			if attempt+1 < requestAttempts && isTimeout(err) {
				continue
			}
			break
		}
		responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, 512*1024))
		_ = response.Body.Close()
		if readErr != nil {
			if attempt+1 < requestAttempts && isTimeout(readErr) {
				continue
			}
			return fmt.Errorf("enrollment service response could not be read: %w", readErr)
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return fmt.Errorf("enrollment service returned HTTP %d", response.StatusCode)
		}
		if err := json.Unmarshal(responseBody, result); err != nil {
			return fmt.Errorf("enrollment service response is invalid: %w", err)
		}
		return nil
	}
	return fmt.Errorf("enrollment service is unavailable: %w", lastErr)
}

func isTimeout(err error) bool {
	var timeout net.Error
	return errors.As(err, &timeout) && timeout.Timeout()
}

func dialWithDNSRetry(dialer *net.Dialer) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		connection, err := dialer.DialContext(ctx, network, address)
		var dnsError *net.DNSError
		if err == nil || !errors.As(err, &dnsError) || !dnsError.IsTimeout {
			return connection, err
		}
		return dialer.DialContext(ctx, network, address)
	}
}

func (client *Client) Enroll(invitation, requestID, credential, csr string) (EnrollmentResult, error) {
	var result EnrollmentResult
	err := client.post("/v1/enroll", map[string]string{
		"invitation":            invitation,
		"request_id":            requestID,
		"enrollment_credential": credential,
		"csr":                   csr,
	}, nil, &result)
	return result, err
}

func (client *Client) Renew(requestID, csr string, current *tls.Certificate) (RenewalResult, error) {
	var result RenewalResult
	err := client.post("/v1/renew", map[string]string{
		"request_id": requestID,
		"csr":        csr,
	}, current, &result)
	return result, err
}

func (client *Client) ConfirmRotation(requestID string, current *tls.Certificate) error {
	var result map[string]any
	return client.post("/v1/rotation-confirm", map[string]string{"request_id": requestID}, current, &result)
}
