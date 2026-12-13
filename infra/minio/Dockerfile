# MinIO for local dev and integration tests only (prod uses AWS S3, ADR 0001).
# Prebuilt MinIO images can no longer be pulled (issue 001), so build the
# server and the mc client from source at pinned release tags (ADR 0002).
# MinIO is AGPL-3.0; it runs as a separate dev tool and is not linked into the app.

FROM golang:1.24-alpine AS build
RUN apk add --no-cache git
ENV CGO_ENABLED=0 GOFLAGS=-trimpath

ARG MINIO_VERSION=RELEASE.2025-10-15T17-29-55Z
ARG MC_VERSION=RELEASE.2025-08-13T08-35-41Z

RUN git clone --depth 1 --branch "${MINIO_VERSION}" https://github.com/minio/minio /src/minio \
 && cd /src/minio && go build -ldflags "-s -w" -o /out/minio .
RUN git clone --depth 1 --branch "${MC_VERSION}" https://github.com/minio/mc /src/mc \
 && cd /src/mc && go build -ldflags "-s -w" -o /out/mc .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /out/minio /out/mc /usr/local/bin/
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh
EXPOSE 9000 9001
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
