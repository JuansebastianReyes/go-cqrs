ARG GO_VERSION=1.21
ARG SERVICE=feed-service

FROM golang:${GO_VERSION}-alpine AS builder

RUN go env -w GOPROXY=direct
RUN apk add --no-cache git
RUN apk --no-cache add ca-certificates && update-ca-certificates

WORKDIR /src

COPY ./go.mod ./go.sum ./
RUN go mod download

COPY . .

RUN go install ./${SERVICE}

FROM alpine:latest

RUN apk --no-cache add ca-certificates && update-ca-certificates
WORKDIR /app
COPY --from=builder /go/bin/${SERVICE} /app/service

EXPOSE 8080

CMD ["sh","-c","exec /app/service"]
