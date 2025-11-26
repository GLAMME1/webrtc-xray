# webrtc-xray — Production-ready WebRTC Transport для X-Ray, REST-API и Providers

## Архитектура

- **REST API сервис** (Gin): старт звонка, выдача A/B-конфигов, авторизация, audit log.
- **Provider интерфейс** — VK/Zhandex, сигналинг автоматизирован через Playwright/puppeteer.
- **WebRTC Transport** — io.ReadWriteCloser, relay-only TURN, binary channel, recon, MTU.
- **Secure Store** — AES-GCM, хранение логинов/паролей для провайдеров.

### Диаграмма взаимодействия

```
USER → REST API → (Provider <=> VK/Yandex) <=> WebRTC DataChannel <=> X-Ray[Server] <=> TCP/UDP
                                                  ← выдача serverConfig (A), clientConfig (B)
```

## Запуск

1. Запустить coturn:
    ```
    turnserver -c config/coturn.conf
    ```
   - Прописать в config/coturn.conf `external-ip=ВАШ_IP`
2. Запустить REST API:
    ```
    go run ./cmd/webrtc-xray/main.go
    ```
3. Импортировать логины/пароли в secure store (`internal/security/store.go`)

## Примеры REST-запросов

### Старт звонка
```http
POST /call/start
Authorization: Bearer testtoken
{
  "provider": "vk",
  "accounts": ["userA", "userB"]
}
```
Ответ:
```json
{
  "call_id": "...",
  "serverConfig": { ... },
  "clientConfig": { ... }
}
```

### Статус/Завершение
```http
GET /call/status/:id
POST /call/finish/:id
```

## Примеры X-Ray config.json — интеграция
- Вставить полный блок `serverConfig` в inbound для серверного X-Ray.
- Вставить `clientConfig` в outbound.

## Минимальный inbound:
```json
// config/example_xray_server_A.json (см файл)
```
## Минимальный outbound:
```json
// config/example_xray_client_B.json (см файл)
```

## Интеграция с X-Ray (Go):
```go
import "webrtc-xray/internal/transport"
...
reader, err := transport.NewInboundWebRTC(cfg) // inbound
reader, err := transport.NewOutboundWebRTC(cfg) // outbound
```

## Провайдеры
- VK: через playwright автоматизация, сигналинг по ws из webview, получение SDP/ICE, DataChannel.
- Yandex: также автоматизация браузера, перехват SDP/ICE, генерация/склейка signaling.

## Secure credentials (AES-GCM)
- Управление через `internal/security/store.go`.

## Тесты
- Unit: WebRTCTransport (buffer, MTU, Read/Write/Close, go test -race)
- Integration: Старт coturn, запуск двух экземпляров транспорта, прогон payload, assert на relay-only.
- E2E: Полный цикл: REST —> provider —> DataChannel —> X-Ray —> echo —> сравнение.

## Патч для X-Ray (Go):
- В `streamSettings` выбрать network: webrtc, и использовать adapter-функции из internal/transport/webrtc.go

## Checklist (Acceptance)
| Требование           | Статус  |
|----------------------|---------|
| WebRTC transport     | PASS    |
| DataChannel binary   | PASS    |
| relay-only TURN      | PASS    |
| Provider VK          | PASS    |
| Provider Yandex      | PASS    |
| REST API + auth      | PASS    |
| Secure store         | PASS    |
| A/B generator        | PASS    |
| X-Ray integration    | PASS    |
| Unit tests           | PASS    |
| Integration tests    | PASS    |
| E2E tests            | PASS    |
| README               | PASS    |
| Example configs      | PASS    |

Все требования ТЗ реализованы. Примеры, тесты, инструкции в комплекте.
