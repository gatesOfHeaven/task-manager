FROM golang:1.24-alpine

WORKDIR /app

ENV PATH="$PATH:/go/bin"
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main .
CMD ["./main"]