FROM alpine:edge

WORKDIR /build

COPY . .

RUN apk update
RUN apk add go
RUN go build .

EXPOSE 8080

CMD ["./app"]
