# Build context: the folder above this one (see docker-compose.yml), because the
# program uses the features of ../shop.
FROM golang:1.27 AS build
WORKDIR /src
COPY shop ./shop
COPY embedded ./embedded
WORKDIR /src/embedded
RUN go mod download
RUN CGO_ENABLED=0 go build -trimpath -o /out/shop .

FROM alpine:3.22
RUN adduser -D -u 10001 shop
COPY --from=build /out/shop /shop
USER 10001
ENTRYPOINT ["/shop"]
