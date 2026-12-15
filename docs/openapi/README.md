# OpenAPI / Swagger — документация API

Спецификации [OpenAPI 3.0.3](https://spec.openapis.org/oas/v3.0.3) для каждого
микросервиса платформы. Файлы самодостаточны: все схемы и параметры определены
внутри `components`, внешних `$ref` нет.

## Файлы

| Сервис | Порт | Спецификация |
|--------|------|--------------|
| API Gateway (единая внешняя точка входа) | 8080 | [`api-gateway.yaml`](./api-gateway.yaml) |
| auth-service | 8081 | [`auth-service.yaml`](./auth-service.yaml) |
| subreddit-service | 8082 | [`subreddit-service.yaml`](./subreddit-service.yaml) |
| post-service | 8083 | [`post-service.yaml`](./post-service.yaml) |
| comment-service | 8084 | [`comment-service.yaml`](./comment-service.yaml) |
| vote-service | 8085 | [`vote-service.yaml`](./vote-service.yaml) |
| notification-service | 8086 | [`notification-service.yaml`](./notification-service.yaml) |
| media-service | 8087 | [`media-service.yaml`](./media-service.yaml) |

> **С чего начать.** Если вы работаете с системой снаружи — используйте
> `api-gateway.yaml`: там описаны все внешние маршруты, JWT-аутентификация и
> поведение прокси. Спецификации отдельных сервисов удобны для отладки прямых
> вызовов внутри docker-сети.

## Авторизация

Внешние защищённые маршруты (см. `api-gateway.yaml`) требуют
`Authorization: Bearer <jwt>`. Токен выдаёт `POST /login`. Gateway проверяет
подпись HS256 и пробрасывает downstream доверенный заголовок `X-User-ID`
(клиентский `X-User-ID` всегда отбрасывается). Спецификации отдельных сервисов
описывают заголовок `X-User-ID` напрямую — его проставляет gateway.

## Как посмотреть

Любой из вариантов:

- **Swagger Editor (онлайн):** откройте <https://editor.swagger.io> и вставьте
  содержимое нужного `.yaml` (File → Import file).
- **Redocly CLI (локально):**
  ```bash
  npx @redocly/cli preview-docs docs/openapi/api-gateway.yaml
  ```
- **Swagger UI в Docker (просмотр на http://localhost:8089):**
  ```bash
  docker run --rm -p 8089:8080 \
    -e SWAGGER_JSON=/spec/api-gateway.yaml \
    -v "${PWD}/docs/openapi:/spec:ro" \
    swaggerapi/swagger-ui
  ```
  Замените имя файла в `SWAGGER_JSON`, чтобы открыть другой сервис.
- **Импорт в Postman / Insomnia:** Import → выберите `.yaml` (поддерживается
  OpenAPI 3.0).

## Проверка / линт

```bash
npx @redocly/cli lint docs/openapi/*.yaml
```
