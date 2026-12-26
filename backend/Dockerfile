ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-trixie as dev
WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
CMD ["go","run","./cmd/server"]