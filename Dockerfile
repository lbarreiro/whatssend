FROM golang:1.26-alpine AS builder

RUN apk add --no-cache build-base

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go get go.mau.fi/whatsmeow@latest && go mod tidy && go test ./...

RUN CGO_ENABLED=1 GOOS=linux go build -o /whatssend ./cmd/whatssend


FROM alpine:3.22

RUN apk add --no-cache ca-certificates sqlite

WORKDIR /app

COPY --from=builder /whatssend /app/whatssend
COPY web /app/web

RUN mkdir -p /app/data

EXPOSE 8082

CMD ["./whatssend"]
