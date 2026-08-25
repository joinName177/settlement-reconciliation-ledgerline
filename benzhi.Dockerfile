FROM golang:1.26-bookworm

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /settlement-api ./cmd/api

ENV SETTLEMENT_HTTP_ADDR=:8080
EXPOSE 8080
CMD ["/settlement-api"]

