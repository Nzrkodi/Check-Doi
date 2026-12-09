# DuitKu AI — Phase 1
Prototype Telegram bot, Go Fiber, PostgreSQL, Redis. Private chats only. Records IDR income/expenses and supports /start, /help, /saldo. AI receives transaction text; disclose this to users before public launch.

## Setup
1. `cp .env.example .env` and fill in secrets. Generate two independent random values with `openssl rand -hex 32` for database password and webhook secret. Use the same database password in DATABASE_URL. Use shell-safe values (hex for generated secrets). Set PUBLIC_URL to your HTTPS bot domain, not the AI gateway.
2. `docker compose up -d --build` then `curl http://localhost:8080/health`.
3. Configure HTTPS reverse proxy (example nginx location below), then `./webhook.sh`. This replaces the existing webhook for the token. Use a dedicated bot.
4. Send /start, then `gaji 8 juta, beli kopi 25rb dan bensin 50rb`, then /saldo. On an empty database expected balance is Rp7925000.

```nginx
location /webhook/telegram {
    proxy_pass http://127.0.0.1:8080;
    proxy_read_timeout 60s;
}
```

## Gateway
Default assumes POST /v1/chat/completions with Bearer authentication and OpenAI response format. Set AI_FORMAT=anthropic for POST /v1/messages with x-api-key. A different custom contract requires adapting parse() in main.go. Model ID is supplied by user, not verified. Do not share credentials.

## Limitations
Build requires Go 1.27 (see go.mod). go.sum is committed; Docker build uses it with go mod download. Unit tests cover parse() and rupiah() only (`go test ./...`); no live integration tests performed. Schema is initialized automatically at startup. processed_updates rows older than 90 days are deleted daily. Redis rate limit 10 AI requests/user/minute; database unique update ID prevents duplicate writes on webhook retry. Responses are sent after commit, so a Telegram send failure may leave a recorded transaction without a reply. AI extraction can be incorrect; no confirmation/edit/delete flow yet. Dates use insertion time, not dates mentioned in text. Balance is recorded income minus expenses, not actual bank balance. No subscriptions, reporting, privacy deletion, durable outbox or background queue yet. Do not launch commercially until these and security/privacy controls are addressed. Back up PostgreSQL; docker compose down -v deletes stored data.
