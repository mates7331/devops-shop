FROM golang:1.27.4-alpine3.24

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /bin/eshop-backend

FROM alpine:3.24

COPY --from=0 /bin/eshop-backend /bin/eshop-backend

EXPOSE 8080
CMD ["/bin/eshop-backend"]
