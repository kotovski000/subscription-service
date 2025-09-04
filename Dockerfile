FROM golang:1.23.8

WORKDIR ${GOPATH}/subscription-service/
COPY . ${GOPATH}/subscription-service/

RUN go mod download



RUN go build -o /build ./cmd/server \
    && go clean -cache -modcache


EXPOSE 8080

CMD ["/build"]