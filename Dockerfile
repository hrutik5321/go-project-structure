FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/bin/server ./cmd/server

FROM alpine:3.21
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app

COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/docs /app/docs

EXPOSE 8080
USER app
ENTRYPOINT ["/app/server"]
