FROM golang:1.24.5-alpine AS builder

# ENV GOPROXY=direct
ENV GOSUMDB=off

WORKDIR /build
COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /ip-api \
    ./cmd/ip-api/main.go

FROM alpine:latest AS runtime

WORKDIR /app
COPY --from=builder /ip-api .
COPY config/ ./config/

RUN apk add --no-cache ca-certificates

EXPOSE 8081
CMD ["./ip-api"]