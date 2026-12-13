#!/usr/bin/env sh
# Inicializador do Conectaê Crypt Agent (Linux/macOS). Arquivos como argumento são processados direto.
cd "$(dirname "$0")" || exit 1
if [ ! -x bin/crypt-agent ]; then
  command -v go >/dev/null 2>&1 || { echo "[erro] Go não encontrado (https://go.dev/dl/)"; exit 1; }
  [ -f go.sum ] || go mod tidy
  mkdir -p bin && go build -o bin/crypt-agent ./cmd/crypt-agent || exit 1
fi
if [ -n "$1" ] && [ -f "$1" ]; then exec bin/crypt-agent auto "$@"; fi
exec bin/crypt-agent "$@"
