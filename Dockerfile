FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/api ./cmd/api

FROM alpine:3.23
COPY --from=build /bin/api /usr/local/bin/api
USER nobody
EXPOSE 8080
ENTRYPOINT ["api"]
