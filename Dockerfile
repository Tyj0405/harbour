FROM --platform=${BUILDPLATFORM} golang:1.26 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY --from=bufbuild/buf:latest /usr/local/bin/buf /go/bin/buf
COPY proto ./proto
COPY buf.gen.yaml ./
RUN buf generate

COPY --from=sqlc/sqlc:latest /workspace/sqlc /go/bin/sqlc
COPY db ./db
COPY sqlc.yaml ./
RUN sqlc generate

COPY internal ./internal
COPY pkg ./pkg
COPY cmd ./cmd
COPY *.go ./

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -v -o /harbour-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -v -o /harbour-healthcheck ./cmd/healthcheck

FROM scratch AS  binary

COPY --from=build /harbour-server /
COPY --from=build /harbour-healthcheck /

FROM gcr.io/distroless/base-debian13

USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=5m --timeout=3s \
              CMD ./harbour-healthcheck http://localhost:8080 || exit 1

WORKDIR /

COPY --from=build /harbour-server /
COPY --from=build /harbour-healthcheck /

ENTRYPOINT ["/harbour-server"]