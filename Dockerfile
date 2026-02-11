FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /inter-face .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /inter-face /usr/local/bin/inter-face
RUN mkdir -p /data/.ssh
ENV HOST=0.0.0.0
ENV PORT=23234
ENV HOST_KEY_PATH=/data/.ssh/host_key
EXPOSE 23234
CMD ["inter-face"]
