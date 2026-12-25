# One image: sakuplan-api (default), sakuplan-worker, sakuplan-setpassword, sakuplan-migrate (goose, with the migrations).
FROM golang:1.26.12-alpine3.24 AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
RUN CGO_ENABLED=0 GOBIN=/out go install -trimpath -ldflags="-s -w" -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.27.3
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker ./cmd/setpassword

FROM alpine:3.24.1
# upgrade: security fixes released after the base image tag
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/api /usr/local/bin/sakuplan-api
# Run from the same image with another entrypoint: docker run --entrypoint sakuplan-worker ...
COPY --from=build /out/worker /usr/local/bin/sakuplan-worker
COPY --from=build /out/setpassword /usr/local/bin/sakuplan-setpassword
COPY --from=build /out/goose /usr/local/bin/sakuplan-migrate
COPY db/migrations /app/migrations
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sakuplan-api"]
