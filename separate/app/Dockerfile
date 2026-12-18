# Build context: the examples folder (see docker-compose.yml), because the program
# uses the features of ../../shop.
FROM golang:1.27 AS build
WORKDIR /src
COPY shop ./shop
COPY separate/app ./separate/app
WORKDIR /src/separate/app
RUN go mod download
RUN CGO_ENABLED=0 go build -trimpath -o /out/features .

FROM alpine:3.22
RUN adduser -D -u 10001 features \
 && mkdir -p /run/shop && chown 10001 /run/shop
COPY --from=build /out/features /features
USER 10001
ENTRYPOINT ["/features"]
