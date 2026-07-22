FROM --platform=${BUILDPLATFORM} golang:1.26-alpine as build

RUN apk --no-cache add geos-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY --from=bufbuild/buf:latest /usr/local/bin/buf /go/bin/buf
COPY proto buf.gen.yaml ./
RUN buf generate

COPY --from=sqlc/sqlc:latest /usr/local/bin/sqlc /go/bin/buf
COPY db sqlc.yaml
RUN sqlc generate

COPY internal pkg cmd ./

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0  GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -v -o /go/bin/harbour-server ./cmd/server

FROM gcr.io/distroless/base-debian-13

USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=5m --timeout=3s \
              CMD curl -f http://localhost:8080/ || exit 1

WORKDIR /

COPY --from=build /go/bin/harbour-server /harbour-server

ENTRYPOINT ["/harbour-server"]