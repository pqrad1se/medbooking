FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/app

FROM alpine:3.20
RUN adduser -D -H app
WORKDIR /app
COPY --from=builder /out/app .
USER app
EXPOSE 8080
CMD ["./app"]
