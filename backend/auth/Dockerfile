FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY auth ./auth
RUN CGO_ENABLED=0 go build -trimpath -o /out/auth ./auth/cmd/auth

FROM alpine:3.23
COPY --from=build /out/auth /usr/local/bin/auth
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/auth"]
