FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY progress/ progress/
RUN CGO_ENABLED=0 go build -trimpath -o /out/progress ./progress

FROM alpine:3.23
USER 65534:65534
COPY --from=build /out/progress /usr/local/bin/progress
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/progress"]
