FROM golang:1.25-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o evaluator ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /build/evaluator .
COPY --from=builder /build/ground_truth ./ground_truth

RUN mkdir -p storage && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["./evaluator", "serve"]
