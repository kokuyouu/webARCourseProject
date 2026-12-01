FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY gateway ./gateway
COPY migrations ./migrations
RUN CGO_ENABLED=0 go build -trimpath -o /gateway ./gateway && CGO_ENABLED=0 go build -trimpath -o /migrate ./migrations

FROM alpine:3.23
COPY --from=build /gateway /migrate /usr/local/bin/
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["gateway"]
