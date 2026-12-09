#!/bin/sh
set -eu
set -a
. ./.env
set +a
: "${TELEGRAM_BOT_TOKEN:?}" "${TELEGRAM_WEBHOOK_SECRET:?}" "${PUBLIC_URL:?}"
curl --fail-with-body -sS -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/setWebhook" --data-urlencode "url=${PUBLIC_URL%/}/webhook/telegram" --data-urlencode "secret_token=${TELEGRAM_WEBHOOK_SECRET}" --data-urlencode 'allowed_updates=["message"]'
printf '\n'
