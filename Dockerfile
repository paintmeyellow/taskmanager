FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /main ./cmd/taskmanager/main.go

FROM scratch
COPY --from=builder /main /main
ENTRYPOINT ["/main"]
