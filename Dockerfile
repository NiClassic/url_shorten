FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod .

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o urlshortener

FROM scratch

WORKDIR /app

COPY --from=builder /app/urlshortener .

USER 65534:65534

EXPOSE 8080

ENTRYPOINT ["./urlshortener"]
