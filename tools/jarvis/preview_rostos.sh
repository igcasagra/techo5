#!/bin/bash
# Gera ~/rostos.png com todas as expressoes do rosto (sem tocar na Echo).
# Uso: bash preview_rostos.sh [branch]
set -euo pipefail
BRANCH="${1:-echo-jarvis}"
D=$(mktemp -d "$HOME/techo5-prev.XXXXXX")
git clone -q --depth 1 --branch "$BRANCH" https://github.com/igcasagra/techo5 "$D/src"
docker run --rm -v "$D/src":/src:z -v "$D":/out:z -e FACE_PREVIEW_DIR=/out -w /src/echod golang:1.27 \
  sh -ec "go test ./internal/feature/display -run TestFacePreview -count=1"
cp "$D/rostos.png" "$HOME/rostos.png"
ls -l "$HOME/rostos.png"
echo "OK: ~/rostos.png ($BRANCH, $(git -C "$D/src" rev-parse --short HEAD))"
