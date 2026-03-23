FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/api ./cmd/api

FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /bin/api .
COPY --from=builder /app/gobox.yml .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080 9090
CMD ["./api"]
