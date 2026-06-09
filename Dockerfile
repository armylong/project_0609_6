FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o cron-scheduler main.go

FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/cron-scheduler .
COPY --from=builder /app/data ./data

EXPOSE 8085

CMD ["./cron-scheduler", "serve"]
