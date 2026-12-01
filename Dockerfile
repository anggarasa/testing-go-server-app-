FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /server main.go

FROM alpine:3.21
ENV PORT=8080
COPY --from=builder /server /server
EXPOSE 8080
CMD ["/server"]
