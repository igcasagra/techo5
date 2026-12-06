#!/bin/bash
# Compila o TECHO5 a partir do fork igcasagra/techo5 (branch echo-jarvis ou a que voce passar).
# Nao altera nada na Echo. Gera ~/echod-arm-followup2 (+ .sha256), o mesmo nome que atualiza_echo.sh usa.
# Uso: bash compila_fork.sh [branch]
set -euo pipefail
BRANCH="${1:-echo-jarvis}"
D=$(mktemp -d "$HOME/techo5-fork.XXXXXX")
git clone -q --depth 1 --branch "$BRANCH" https://github.com/igcasagra/techo5 "$D/src"
C=$(git -C "$D/src" rev-parse --short HEAD)
echo "Compilando $BRANCH ($C)..."
P=github.com/HuskerMinion/techo5/echod/internal/layout
docker run --rm -v "$D/src":/src:z -v "$D":/out:z -w /src/echod golang:1.27 sh -ec "
  go test ./internal/lib/realtime
  CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -buildvcs=false -trimpath \
    -ldflags \"-s -w -X $P.Version=v1.6.64 -X $P.GitCommit=$C-followup-fork -X $P.BuildDate=\$(date -u +%Y-%m-%dT%H:%M:%SZ)\" \
    -o /out/echod-arm ./cmd/echod
"
cp "$D/echod-arm" "$HOME/echod-arm-followup2"
(cd "$HOME" && sha256sum echod-arm-followup2 > echod-arm-followup2.sha256)
ls -l "$HOME"/echod-arm-followup2*
echo "OK: binario em ~/echod-arm-followup2 (a partir do fork, $BRANCH, $C)"
