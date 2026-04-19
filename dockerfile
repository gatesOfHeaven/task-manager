FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV PATH="$PATH:/go/bin"

RUN apk add --no-cache \
    make=4.4.1-r3

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN make build

FROM alpine:latest

RUN adduser -D backend 
WORKDIR /app

COPY --from=builder --chown=backend:backend /app/bin/* .
USER backend

CMD ["./main"]
