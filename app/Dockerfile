FROM golang:1.25

WORKDIR /workspace

RUN go install github.com/air-verse/air@v1.61.7

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080