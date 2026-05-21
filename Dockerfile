FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /autotune ./cmd/demo/

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /autotune /autotune
COPY config.yaml /config.yaml
COPY web/ /web/
EXPOSE 8080
CMD ["/autotune"]