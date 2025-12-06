FROM golang:1.25.4 AS builder

WORKDIR /build

# Ensure a portable, static-ish binary
ENV CGO_ENABLED=0 

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o url-shortener ./cmd/url-shortener

FROM gcr.io/distroless/static AS app

COPY --from=builder /build/url-shortener /usr/local/bin/url-shortener

ENTRYPOINT ["/usr/local/bin/url-shortener"]

FROM gcr.io/distroless/static AS migrate

COPY --from=builder /go/bin/goose /usr/local/bin/goose

ENTRYPOINT ["/usr/local/bin/goose"]
