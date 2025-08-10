FROM golang:1.23 AS builder

COPY . /source/
WORKDIR /source/

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o ./bin/CRUD cmd/main.go

FROM gcr.io/distroless/static-debian12

WORKDIR /root/
COPY --from=builder /source/bin/CRUD .
COPY .conf.env .
COPY .env .

CMD ["/root/CRUD"]