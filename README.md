# auth-service

Сервис входа и выпуска JWT для микросервисов. Пароль проверяется в Active Directory,
данные сотрудников хранятся в своей БД, остальные сервисы проверяют токен сами по JWKS.

## Решения

| Решение | Значение |
|---|---|
| Подпись токенов | RS256 (RSA 2048), ключи в `JWT_KEYS_DIR`, активный — `JWT_ACTIVE_KID`; RS256 проверяется и в Go, и в .NET без доп. библиотек |
| Access-токен | 10 минут, на фронте только в памяти |
| Refresh-токен | 14 дней, httpOnly cookie `Secure; SameSite=Strict; Path=/auth`; в БД только sha256-хеш; повторное использование отзывает всю сессию |
| iss / aud | `auth-service` / `internal` |
| Claims | `sub, iss, aud, exp, iat, jti, dept, sub_dept, pos, role` |
| ID сотрудника | `id` (int) переносится из исходной системы как есть; `userId` — ID учётной записи (Identity) |
| Логин | логин AD = часть email до `@`; сотрудник ищется по ней без учёта регистра |
| Роли | поле `role` у сотрудника: `super_admin` (всё) и `basic` (по умолчанию) |
| Проверка пароля | Active Directory; AD недоступна → 503 |
| Сотрудники | приходят из исходного микросервиса: разовый перенос, потом синхронизация |
| Клиент | только веб, фронт и API на одном домене через gateway |

## Структура

```
cmd/main.go
internal/app                          сборка зависимостей и запуск сервера
internal/configs                      конфиг из env (configs.AppSettings)
internal/logger                       zerolog
internal/errs                         общие ошибки
internal/domain                       модели (GORM + JSON)
internal/keys                         ключи подписи и JWKS
internal/repository                   репозитории на GORM
internal/service                      бизнес-логика
internal/service/ports                интерфейсы репозиториев и сервисов
internal/infrastructure/database      подключение к Postgres и миграции
internal/delivery/dto                 запросы и ответы API
internal/delivery/http                routes.go, handlers, middleware, response
```

## Локальный запуск

```bash
docker network create activeone   # один раз на машине
cp .env.example .env      # заполнить POSTGRES_* и AD_*
make keys                 # secrets/jwt/2026-12-key1.pem
go mod tidy
make docker-dev           # БД и сервис на 127.0.0.1
curl http://127.0.0.1:8000/health
curl http://127.0.0.1:8000/.well-known/jwks.json
```

## Ротация ключа

1. `make keys KID=2027-06-key2` и перезапуск: новый ключ появился в JWKS.
2. Через 5 минут (кэш JWKS в сервисах) поставить `JWT_ACTIVE_KID=2027-06-key2` и перезапустить.
3. Через 10 минут (срок access-токена) заменить старый ключ публичным:
   `openssl pkey -in 2026-12-key1.pem -pubout -out 2026-12-key1.pub.pem`, удалить `2026-12-key1.pem`.
4. Позже удалить и `.pub.pem`.
