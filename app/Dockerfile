FROM alpine:edge

WORKDIR /src

COPY . .

RUN apk update
RUN apk add go
RUN go build -o /bin/eshop-backend

FROM alpine:edge

COPY --from=0 /bin/eshop-backend /bin/eshop-backend

EXPOSE 8080
CMD ["/bin/eshop-backend"]
