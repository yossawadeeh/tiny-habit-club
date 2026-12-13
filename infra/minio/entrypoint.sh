#!/bin/sh
# Start MinIO, make sure the app bucket exists and is private, then report
# ready. The healthcheck waits for /tmp/ready, so `docker compose up --wait`
# returns only once the bucket can be used.
set -eu

: "${MINIO_BUCKET:?MINIO_BUCKET is required}"

rm -f /tmp/ready
minio server /data --address :9000 --console-address :9001 &
pid=$!
# Forward stop signals so MinIO shuts down cleanly before the container exits.
trap 'kill -TERM "$pid" 2>/dev/null; wait "$pid"; exit 0' TERM INT

until mc alias set local http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null 2>&1; do
  sleep 1
done
mc mb --ignore-existing "local/$MINIO_BUCKET"
# BR-L: no anonymous access; objects are read only through presigned URLs.
mc anonymous set none "local/$MINIO_BUCKET"
touch /tmp/ready

wait "$pid"
