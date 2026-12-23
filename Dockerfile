FROM golang:1.25-alpine AS tools
ENV CGO_ENABLED=0
RUN go install -tags='no_clickhouse no_mssql no_mysql no_sqlite3 no_ydb no_libsql no_vertica' github.com/pressly/goose/v3/cmd/goose@v3.23.1

FROM alpine:3.22 AS migrations
COPY --from=tools /go/bin/goose /usr/local/bin/goose
COPY migrations /migrations
USER 65532:65532
ENTRYPOINT ["goose", "-dir", "/migrations"]
CMD ["up"]

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY api ./api
RUN CGO_ENABLED=0 go build -trimpath -o /orders ./cmd/main

FROM alpine:3.22 AS app
WORKDIR /app
COPY --from=build /orders ./orders
COPY configs ./configs
ENV CONFIG_PATH=configs/dev.yaml
USER 65532:65532
EXPOSE 8080 8081 9090
HEALTHCHECK --interval=10s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8081/system/readyz || exit 1
ENTRYPOINT ["./orders"]
