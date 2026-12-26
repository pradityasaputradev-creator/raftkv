FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

FROM alpine:3.22
WORKDIR /app
COPY --from=build /server /server
ENTRYPOINT ["/server"]
