# --- build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /webhook-dispatcher ./cmd

# --- run stage ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /webhook-dispatcher /webhook-dispatcher
EXPOSE 8080
ENTRYPOINT ["/webhook-dispatcher"]
