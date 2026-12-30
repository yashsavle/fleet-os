FROM --platform=$BUILDPLATFORM golang:1.22.12-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY gen/go ./gen/go
COPY services/fleet-registry ./services/fleet-registry
COPY tests/integration/registry-probe ./tests/integration/registry-probe
ARG TARGETARCH
RUN GOARCH=$TARGETARCH CGO_ENABLED=0 go build -p 2 -trimpath -ldflags="-s -w" -o /out/fleet-registry ./services/fleet-registry/cmd/fleet-registry
RUN GOARCH=$TARGETARCH CGO_ENABLED=0 go build -p 2 -trimpath -ldflags="-s -w" -o /out/registry-probe ./tests/integration/registry-probe

FROM gcr.io/distroless/static-debian12:nonroot@sha256:aef9602f8710ec12bde19d593fed1f76c708531bb7aba205110f1029786ead7b AS probe
COPY --from=build /out/registry-probe /registry-probe
USER nonroot:nonroot
ENTRYPOINT ["/registry-probe"]

FROM gcr.io/distroless/static-debian12:nonroot@sha256:aef9602f8710ec12bde19d593fed1f76c708531bb7aba205110f1029786ead7b AS runtime
COPY --from=build /out/fleet-registry /fleet-registry
EXPOSE 8080 9090
USER nonroot:nonroot
ENTRYPOINT ["/fleet-registry"]
