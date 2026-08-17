FROM golang:1.21 as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /aegis ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /aegis /aegis
ENV HTTP_ADDR=:8080
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/aegis"]
