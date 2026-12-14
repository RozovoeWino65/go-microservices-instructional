FROM golang:1.22-alpine AS builder

WORKDIR /src

# git is useful for some module fetches; ca-certificates for HTTPS.
RUN apk add --no-cache git ca-certificates

# Cache dependencies before copying the whole source tree.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Static, stripped, reproducible binary.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/server /app/server

RUN mkdir -p /app/uploads
ENV STORAGE_PATH=/app/uploads

EXPOSE 8087

ENTRYPOINT ["/app/server"]
