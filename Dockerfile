FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o portfolio-ssh .

FROM alpine:latest
RUN apk add --no-cache openssh-keygen
WORKDIR /app
COPY --from=builder /app/portfolio-ssh .
RUN mkdir -p .ssh && ssh-keygen -t ed25519 -f .ssh/portfolio_ed25519 -N ""
EXPOSE 2222
CMD ["./portfolio-ssh"]
