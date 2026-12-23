FROM golang:1.26.12-alpine3.24 AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker

FROM alpine:3.24.1
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/api /usr/local/bin/sakuplan-api
# Runs from the same image: docker run --entrypoint sakuplan-worker ...
COPY --from=build /out/worker /usr/local/bin/sakuplan-worker
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sakuplan-api"]
