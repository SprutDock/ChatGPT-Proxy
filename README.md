# ChatGPT Proxy для macOS, Windows и Linux

Сборки для macOS, Windows и Linux находятся в `dist/`. Windows-пакет по умолчанию собирается для x64. ARM64 можно собрать, задав `SPRU_WINDOWS_ARCH=arm64` и передав совместимые ARM64 stunnel-бинарники. Для Linux доступны архивы x64 и ARM64.

## Структура сертификатного агента

Исходники Go находятся в `cert-agent/` и разделены по роли:

```text
cert-agent/
├── cmd/
│   ├── cert-agent/       CLI агента
│   └── windows-launcher/ Windows UI и запуск ChatGPT
└── internal/
    ├── agent/            регистрация, продление и сценарий ensure
    ├── api/              запросы к сервису сертификатов
    ├── identity/         CSR, сертификаты и активный выпуск
    ├── platform/         системные пути, задачи и процесс stunnel
    ├── state/            состояние, атомарная запись и блокировка
    └── tunnel/           конфигурация и проверка локального mTLS-прокси
```

`cmd/` содержит исполняемые точки входа, `internal/` — пакеты агента, недоступные для импорта извне модуля. Файлы с суффиксами `_darwin.go`, `_windows.go` и `_linux.go` содержат реализацию соответствующей платформы.

## Подключение Codex CLI

На macOS и Windows лаунчер проверяет сертификат, поднимает туннель и настраивает его для Codex CLI. Затем он запускает ChatGPT Desktop. Если ChatGPT Desktop ещё не установлен, настройка Codex CLI всё равно выполняется.

Лаунчер автоматически записывает `HTTP_PROXY` и `HTTPS_PROXY` со значением `http://127.0.0.1:3128` и добавляет локальные и приватные адреса в `NO_PROXY`. Файл расположен в `~/.codex/.env` на macOS, `%USERPROFILE%\.codex\.env` на Windows или в папке из `CODEX_HOME`, если эта переменная доступна лаунчеру. Остальные переменные сохраняются.

Лаунчер при необходимости автоматически перезапускает управляемый фоновый сервер Codex, чтобы тот прочитал новые настройки. При первом применении это может прервать активную сессию Codex. После настройки пользуйтесь обычной командой `codex`. При ошибке применения настроек ChatGPT Desktop всё равно запускается.

## Сертификаты и сборка

Сборка `./build.sh` компилирует исходники `cert-agent` и встраивает его в `.app`. При запуске `launch.sh` вызывает `cert-agent ensure` до старта ChatGPT; если проверка сертификата не проходит, ChatGPT не запускается. В пакет также включаются публичные цепочки клиентского и серверного CA, stunnel и его библиотеки. Закрытый ключ CA приложению не нужен. Агент также проверяет устройство при запуске приложения и по расписанию примерно каждые 12 часов; ротация начинается, когда до истечения сертификата остаётся не больше 10 дней.

Исходники агента находятся в `cert-agent/`. Для другого расположения задайте `SPRU_CERT_AGENT_DIR`. Сборка использует актуальную клиентскую CA-цепочку из `assets/client-ca-chain.pem`; при необходимости её можно переопределить через `SPRU_CLIENT_CA_CHAIN_FILE`. Эта цепочка должна быть PEM и содержать issuing CA и root CA. Также нужны файлы, указанные через `SPRU_SERVER_CA_FILE`, `SPRU_STUNNEL_BINARY` и `SPRU_OPENSSL_LIB_DIR`. Go нужен только на машине сборки.

Без Developer ID используйте обычную ad hoc сборку (`SPRU_PRODUCTION_BUILD=0`). macOS может показать предупреждение при первом открытии загруженного приложения. Для Developer ID-подписи и нотарификации нужны `SPRU_PRODUCTION_BUILD=1`, `SPRU_DEVELOPER_ID` и профиль `notarytool`.

## Сборка Windows

Запустите `build-windows.ps1` на Windows-машине с Go. Перед сборкой задайте `SPRU_SERVER_CA_FILE` и `SPRU_WINDOWS_STUNNEL_DIR`; укажите каталог с `stunnel.exe` и DLL (обычно `bin` из официальной установки), рядом с которым или в родительском каталоге есть `config/openssl.cnf`, `config/fipsmodule.cnf` и `ossl-modules`. Архив распаковывается в два элемента: `ChatGPT Proxy.exe` для запуска и папку `ChatGPT Proxy Files` со всеми зависимостями. Значок и manifest встроены в EXE. `SPRU_CLIENT_CA_CHAIN_FILE` можно не задавать, если подходит `assets/client-ca-chain.pem`. Архитектура по умолчанию — `x64`; для ARM64 задайте `SPRU_WINDOWS_ARCH=arm64`. Скрипт собирает оба EXE и создаёт ZIP в `dist/`.

Пользователь распаковывает архив в доступную для записи папку и запускает `ChatGPT Proxy.exe`. Для запуска ChatGPT Desktop нужна версия из Microsoft Store. При первой регистрации лаунчер показывает окно с индикатором выполнения и защищённым полем для приглашения SprutDock. Перед запуском ChatGPT сертификатный агент проверяет mTLS-соединение через локальный туннель `127.0.0.1:3128`.

Лаунчер не завершает уже открытое приложение ChatGPT. Если оно работает, закройте его и нажмите «Повторить» в окне лаунчера; после этого приложение запускается с локальным прокси. Лаунчер регистрирует пользовательскую задачу для проверки и продления сертификата примерно каждые 12 часов. Если задача недоступна, используется вход пользователя в систему. Задача запускает `cert-agent.exe` напрямую и не открывает окно. `windows-launcher.ps1` остаётся совместимым переходным входом для старых фоновых задач.

## Linux

Нужны пользовательская сессия systemd, Bash и системный stunnel (`stunnel4` на Ubuntu и Debian, `stunnel` на Fedora и Arch). Скачайте архив x64 для `x86_64` или ARM64 для `aarch64` и распакуйте его в постоянную папку. Запускайте `chatgpt-proxy` из терминала под обычным пользователем; в сессии, где вы вошли как root (например, в тестовой ВМ), запуск тоже работает, состояние хранится в `/root/.local/state/sprutdock-proxy`. Через `sudo` из-под обычного пользователя запускать нельзя. При первом запуске введите приглашение SprutDock. Фоновая проверка сертификата запускается после входа в систему и повторяется примерно каждые 12 часов.

Для Debian и Ubuntu `./build-linux.sh` дополнительно собирает пакет `dist/ChatGPT-Proxy-Linux-arm64.deb` (и `-x64`): `sudo apt install ./ChatGPT-Proxy-Linux-arm64.deb`. APT сам подтянет `stunnel4`, файлы встанут в `/opt/chatgpt-proxy`, команда `chatgpt-proxy` появится в `PATH`, в меню появится «ChatGPT Proxy». Значок открывает терминал, поднимает прокси и, если ChatGPT Desktop установлен, сразу запускает его через прокси; при первом запуске просит приглашение SprutDock. Без ChatGPT Desktop тот же значок просто поднимает прокси. После этого прокси работает как пользовательские сервисы systemd, окно можно закрыть. Архив tar.gz остаётся для Fedora и Arch. В сессии, где вы вошли как root, `chatgpt-proxy chatgpt` запускает ChatGPT Desktop с флагом `--no-sandbox`: Chromium иначе отказывается стартовать под root.

- `./chatgpt-proxy chatgpt` запускает установленный ChatGPT Desktop через прокси. Перед этим закройте уже открытый ChatGPT. [Установка ChatGPT для Linux](https://learn.chatgpt.com/docs/linux/linux-app)
- `./chatgpt-proxy codex` запускает установленный Codex CLI через прокси. Аргументы после `codex` передаются в Codex CLI.
- `./chatgpt-proxy start` запускает только прокси на `127.0.0.1:3128`. Для постоянной настройки обычной команды `codex` отдельно выполните `./chatgpt-proxy configure-codex`, чтобы записать прокси в `~/.codex/.env` или `$CODEX_HOME/.env`.
- `./chatgpt-proxy status` показывает состояние регистрации и проверяет локальный порт. `./chatgpt-proxy stop` останавливает прокси и таймер до следующего запуска.

Состояние и лог stunnel хранятся в `$XDG_STATE_HOME/sprutdock-proxy` или `~/.local/state/sprutdock-proxy`. Для обновления распакуйте новый архив в ту же папку и повторно запустите прокси.

### Сборка Linux

На машине с Go и OpenSSL выполните `SPRU_SERVER_CA_FILE=/путь/к/server-ca.pem ./build-linux.sh`. Скрипт работает на macOS и Linux и собирает `dist/ChatGPT-Proxy-Linux-x64.tar.gz` и `dist/ChatGPT-Proxy-Linux-arm64.tar.gz`. Чтобы собрать один архив, задайте `SPRU_LINUX_ARCH=x64` или `SPRU_LINUX_ARCH=arm64`. Сборка включает публичные клиентские и серверные CA. Go нужен только на машине сборки.

## Версия и обновления

Версия приложения задаётся ключами `CFBundleShortVersionString` и `CFBundleVersion` в `Info.plist`. При запуске приложение сравнивает её с последним публичным GitHub Release `SprutDock/ChatGPT-Proxy`. Если доступна новая версия, предлагает скачать архив, проверяет его SHA-256 и подпись приложения, затем заменяет текущий `.app` на том же месте с откатом при ошибке. Если папка приложения недоступна для записи, переместите его в `~/Applications`. Без сети приложение продолжает запуск. Для версии 1.0.2 и старше обновление до 1.0.3 нужно установить вручную с GitHub Releases; после этого приложение устанавливает новые версии напрямую.

Windows-лаунчер ищет `ChatGPT-Proxy-Windows-x64.zip` или `ChatGPT-Proxy-Windows-arm64.zip`, проверяет размер, SHA-256, состав и пути архива, распаковывает его во временную папку и заменяет папку приложения через отдельный процесс. Если переключение не удаётся, предыдущая версия восстанавливается из резервной копии. Для установки обновлений папка приложения и её родительский каталог должны быть доступны для записи.

## Публикация релиза

Увеличьте обе версии в `Info.plist`, соберите macOS-архив командой `./build.sh`, Windows-архивы на Windows-машинах и Linux-архивы командой `./build-linux.sh`, затем отправьте исходники и добавьте архивы в один GitHub Release.

```sh
git push origin main
release_version="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' Info.plist)"
release_tag="v${release_version}"
gh release create "$release_tag" \
  dist/ChatGPT-Proxy-macOS.zip \
  dist/ChatGPT-Proxy-Windows-x64.zip \
  dist/ChatGPT-Proxy-Linux-x64.tar.gz \
  dist/ChatGPT-Proxy-Linux-arm64.tar.gz \
  dist/ChatGPT-Proxy-Linux-x64.deb \
  dist/ChatGPT-Proxy-Linux-arm64.deb \
  --target main --title "$release_tag" --generate-notes
```

Если собран ARM64-пакет, добавьте в команду `dist/ChatGPT-Proxy-Windows-arm64.zip`.
