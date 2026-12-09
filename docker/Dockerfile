FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D bot
COPY bot /usr/local/bin/bot
USER bot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/bot"]
