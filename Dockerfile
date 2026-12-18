FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /oak .
FROM alpine:3.23
RUN apk add --no-cache ca-certificates && mkdir /data && chown 65532 /data
COPY --from=build /oak /usr/local/bin/oak
USER 65532:65532
ENV APP__SERVER__HOST=0.0.0.0 APP__SERVER__PORT=8080 APP__DATA_DIR=/data/reports
EXPOSE 8080
ENTRYPOINT ["oak"]
