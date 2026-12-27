# GO_New_MyLingoStar-

Go-версия **MyLingoStar** (Stage 10b): автономное мобильное / PWA-приложение для изучения языков и тот же модуль, который Star Typing открывает в отсеке **«Иностранные языки»** по адресу `/mobile-module/`.

Ядро берётся из [`Go_Web_Star_Typing`](https://github.com/Teslyar75/Go_Web_Star_Typing) (`pkg/mylingo`). Эталон интерфейса — [`New_MyLingoStar`](https://github.com/Teslyar75/New_MyLingoStar). Контракт общий: те же маршруты `/api/*`, тот же JWT (`Authorization: Bearer` или cookie `st_token`) и та же SQLite-база `star_typing.db`.

Сервер собирается с `CGO_ENABLED=0` (чистый Go, SQLite через `modernc.org/sqlite`).

Версия ядра закреплена в `go.mod`. Чтобы править ядро рядом, создайте `go.work` с папками проекта и `../Go_Web_Star_Typing`.

## Что умеет этот репозиторий

- Поднимает HTTP-сервер `mylingo`.
- Отдаёт `/mobile-module/`: встроенную сборку New_MyLingoStar **или** свою из `MOBILE_MODULE_DIR`.
- Перенаправляет `/` на `/mobile-module/`.
- Отвечает на `/healthz`.
- Обслуживает полный учебный `/api` MyLingoStar: пилоты и вход, языки EN/DE/FR/ES/IT, английский курс, путь обучения, тренажёры, синхронизация `/api/integration/*`, Edge TTS `/api/tts`, каталог Gutenberg, кабинет учителя.
- Корректно останавливается по SIGINT / SIGTERM.

Модуль говорит с программой по протоколу **postMessage v1**:

- модуль → хост: `{source:'mylingo-module', v:1, type}` (`ready`, `pilot`, …);
- хост → модуль: `{source:'star-typing-host', v:1, type}` (`context`, `pilot`, `ticket`, `refresh`).

Обновить встроенную сборку: `scripts/update-site.sh` в репозитории ядра.

## Запуск на своём компьютере

Нужен Go 1.27.5.

```bash
git clone https://github.com/Teslyar75/GO_New_MyLingoStar-.git
cd GO_New_MyLingoStar-
cp .env.example .env   # по желанию
go run ./cmd/mylingo
```

Откройте [http://127.0.0.1:8090/](http://127.0.0.1:8090/) — браузер попадёт на `/mobile-module/`. Войдите тем же позывным и PIN, что в Star Typing, либо зарегистрируйте нового пилота: файл `data/star_typing.db` создастся сам.

Флаги совпадают с переменными окружения (флаг важнее):

| Флаг | Переменная | Смысл |
|---|---|---|
| `-listen` | `LISTEN` | адрес HTTP, по умолчанию `127.0.0.1:8090` |
| `-database` | `DATABASE` | путь к `star_typing.db` |
| `-data-dir` | `DATA_DIR` | каталог данных, ключ JWT, кэш |
| `-mobile-module-dir` | `MOBILE_MODULE_DIR` | готовая веб-сборка модуля |
| `-tts-cache-dir` | `TTS_CACHE_DIR` | кэш mp3 озвучки |
| `-translate-offline` | `TRANSLATE_OFFLINE` | не ходить в сеть за переводом |
| `-secret-key` | `SECRET_KEY` | ключ JWT, не короче 32 знаков |

Чтобы открыть приложение с телефона в той же Wi-Fi сети:

```bash
LISTEN=0.0.0.0:8090 go run ./cmd/mylingo
```

Сборка без CGO:

```bash
CGO_ENABLED=0 go build -trimpath -o dist/mylingo ./cmd/mylingo
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/mylingo.exe ./cmd/mylingo
```

## Docker

```bash
docker compose up --build
```

Сервер слушает порт `8090`, база лежит в томе `mylingo-data` (`/data/star_typing.db`).

## Встраивание в Star Typing («Иностранные языки»)

В полной программе Star Typing модуль живёт по адресу `/mobile-module/` внутри отсека «Иностранные языки». Этот сервер раздаёт тот же путь и тот же `/api`.

Варианты стыковки:

1. **Общая база.** Укажите `DATABASE` на уже существующий `star_typing.db` Star Typing. Пилоты, прогресс пути, отметки слов и задания учителя будут общими. Не запускайте два процесса записи в один файл одновременно.
2. **Готовая сборка New_MyLingoStar.** Соберите веб-экспорт (`build-mobile-module.ps1` в New_MyLingoStar кладёт файлы с базовым путём `/mobile-module`) и задайте каталог:

```bash
MOBILE_MODULE_DIR=/path/to/mobile-module go run ./cmd/mylingo
```

В каталоге должен быть `index.html`. Тогда встроенная сборка не используется.

3. **Отдельный процесс рядом со Star Typing.** MyLingoStar ходит на свой `/api` с Bearer-токеном. Для iframe Star Typing модуль должен открываться с того же origin, что и хост, иначе браузер не даст прочитать `window.parent` и протокол v1 не включится.

Проверка живости: `GET /healthz` возвращает `ok`.

## Совместимость с `star_typing.db`

Ядро открывает базу через `pkg/mylingo` / `pkg/startyping`: применяются только аддитивные миграции (`CREATE IF NOT EXISTS`, `ALTER … ADD`). Старые файлы Star Typing не переписываются. JWT подписывается тем же `SECRET_KEY` / `DATA_DIR/jwt_secret`. Если MyLingoStar и Star Typing должны принимать токены друг друга, укажите один и тот же ключ и один файл базы.

## Проверки

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -o dist/ ./cmd/...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/mylingo.exe ./cmd/mylingo
```

Интеграционные тесты поднимают обработчик и проверяют `mylingo.Routes()`, `/healthz`, `/mobile-module/`, `/api/languages`, `/api/languages/de/path`, `/api/english/sets`, `/api/tts/voices` и `/api/teacher/*`.
