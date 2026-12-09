FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bot .
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D bot
COPY --from=build /bot /usr/local/bin/bot
USER bot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/bot"]
