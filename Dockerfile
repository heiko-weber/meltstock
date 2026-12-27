FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY services ./services
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/server ./services/${SERVICE}

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app \
    && mkdir /data && chown app:app /data
COPY --from=build /out/server /usr/local/bin/server
USER app
ENTRYPOINT ["/usr/local/bin/server"]
