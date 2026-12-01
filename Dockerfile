FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY . .

RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sonovel ./cmd/sonovel

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

ENV TZ=Asia/Shanghai \
    SONOVEL_MODE=web \
    SONOVEL_WEB_HOST=0.0.0.0 \
    SONOVEL_WEB_PORT=7765

WORKDIR /sonovel

COPY --from=builder /out/sonovel /sonovel/sonovel
COPY bundle/config.ini /sonovel/config.ini
COPY bundle/rules/ /sonovel/rules/

RUN mkdir -p /sonovel/downloads /sonovel/logs

EXPOSE 7765

ENTRYPOINT ["/sonovel/sonovel"]
