FROM --platform=$BUILDPLATFORM golang:latest AS builder
WORKDIR /src
ARG TARGETARCH

COPY go.mod ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Use this when Dockerfile is in the same directory as package main.
# COPY . .
# RUN --mount=type=cache,target=/go/pkg/mod \
#     CGO_ENABLED=0 GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /out/pathless .
#
# Otherwise, specify path to package main
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /out/pathless ./one

RUN mkdir -p /out/etc/ssl/certs && \
    cp /etc/ssl/certs/ca-certificates.crt /out/etc/ssl/certs/

FROM scratch
COPY --from=builder /out/pathless /pathless
COPY --from=builder /out/etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

USER 1000
EXPOSE 1000 1001
ENTRYPOINT ["/pathless"]