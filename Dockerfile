FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tvboxgen ./cmd/tvboxgen

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /workspace
COPY --from=build /out/tvboxgen /usr/local/bin/tvboxgen
ENTRYPOINT ["tvboxgen"]
CMD ["-force"]