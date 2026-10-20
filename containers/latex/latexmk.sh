#!/usr/bin/env sh
set -eu

ENGINE=${CONTAINER_ENGINE:-docker}
IMAGE=localhost/mestrado-latex:latest
CONTEXT=$(cd "$(dirname "$0")" && pwd)

if [ $# -lt 1 ]; then
  echo "usage: $0 <project-dir> [latexmk args]" >&2
  exit 2
fi
PROJECT=$(cd "$1" && pwd)
shift

if [ "${LATEX_IMAGE_REBUILD:-0}" = 1 ] || ! "$ENGINE" image inspect "$IMAGE" >/dev/null 2>&1; then
  "$ENGINE" build -t "$IMAGE" -f "$CONTEXT/Containerfile" "$CONTEXT"
fi

case "$ENGINE" in
  podman) USER_ARGS="--userns=keep-id" ;;
  *) USER_ARGS="-u $(id -u):$(id -g)" ;;
esac

# shellcheck disable=SC2086
exec "$ENGINE" run --rm $USER_ARGS -e HOME=/tmp \
  -v "$PROJECT:/work" -w /work "$IMAGE" \
  latexmk -interaction=nonstopmode -halt-on-error "$@"
