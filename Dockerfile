FROM golang:1.21-alpine AS builder
LABEL authors="PiA"
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o shorter .

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/shorter .
EXPOSE 8080
CMD ["./shorter"]