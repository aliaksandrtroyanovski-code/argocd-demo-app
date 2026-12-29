FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY main.go ./

ARG APP_VERSION=local

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.version=${APP_VERSION}" \
    -o /out/app .

FROM scratch

COPY --from=builder /out/app /app

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app"]
