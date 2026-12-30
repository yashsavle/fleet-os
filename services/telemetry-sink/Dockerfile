FROM --platform=$BUILDPLATFORM golang:1.22.12-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY gen/go ./gen/go
COPY services/telemetry-sink ./services/telemetry-sink
ARG TARGETARCH
RUN GOARCH=$TARGETARCH CGO_ENABLED=0 go build -p 2 -trimpath -ldflags="-s -w" \
    -o /out/telemetry-sink ./services/telemetry-sink/cmd/telemetry-sink

FROM gcr.io/distroless/static-debian12:nonroot@sha256:aef9602f8710ec12bde19d593fed1f76c708531bb7aba205110f1029786ead7b

COPY --from=build /out/telemetry-sink /telemetry-sink
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/telemetry-sink"]
