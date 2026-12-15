FROM golang:1.26.8-alpine3.23 AS source
WORKDIR /src
# go.sum* : the file does not exist until the first dependency is added.
COPY go.mod go.sum* ./
RUN go mod download
COPY . .

FROM source AS test
ENV CGO_ENABLED=0
CMD ["go", "test", "-tags", "integration", "./..."]

FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.23.4
RUN adduser -D -H -u 10001 app
COPY --from=build /out/api /usr/local/bin/api
USER app
EXPOSE 8080
ENTRYPOINT ["api"]
