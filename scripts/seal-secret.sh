#!/usr/bin/env bash
set -euo pipefail

# Generate and seal a real Kubernetes Secret for podinfo using kubeseal.
# Requires: kubectl (pointing at your cluster with sealed-secrets-controller) & kubeseal.
#
# Usage:
#   ./scripts/seal-secret.sh <dev|prod>           # auto-generate 32-byte hex secret
#   ./scripts/seal-secret.sh <dev|prod> --stdin   # read secret from stdin or hidden prompt
#
# After generating k8s/overlays/<env>/sealed-secret.yaml, add `- sealed-secret.yaml`
# to resources in k8s/overlays/<env>/kustomization.yaml and commit to Git.

usage() {
  cat >&2 <<EOF
Usage:
  $0 <dev|prod>           Auto-generate a random 32-byte hex secret
  $0 <dev|prod> --stdin   Read secret from stdin (piped) or hidden TTY prompt

Passing secrets as positional CLI arguments is disallowed to avoid shell history
and /proc/<pid>/cmdline exposure.
EOF
}

if [[ $# -lt 1 || $# -gt 2 ]]; then
  usage
  exit 1
fi

ENV="$1"
MODE="${2:-}"
if [[ "$ENV" != "dev" && "$ENV" != "prod" ]]; then
  usage
  exit 1
fi
if [[ -n "$MODE" && "$MODE" != "--stdin" ]]; then
  echo "Error: invalid argument '$MODE'. Secrets must not be passed on the command line." >&2
  usage
  exit 1
fi

for cmd in kubectl kubeseal; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: required command '$cmd' not found in PATH." >&2
    exit 1
  fi
done
if [[ "$MODE" != "--stdin" ]] && ! command -v openssl >/dev/null 2>&1; then
  echo "Error: required command 'openssl' not found in PATH." >&2
  exit 1
fi

CURRENT_CTX="$(kubectl config current-context 2>/dev/null || true)"
if [[ -z "$CURRENT_CTX" ]]; then
  echo "Error: no active kubectl context configured. Select a target cluster context first." >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
OUT_DIR="${REPO_ROOT}/k8s/overlays/${ENV}"
OUT_FILE="${OUT_DIR}/sealed-secret.yaml"

if [[ ! -d "$OUT_DIR" ]]; then
  echo "Error: overlay directory '$OUT_DIR' does not exist." >&2
  exit 1
fi

if [[ "$MODE" == "--stdin" ]]; then
  if [[ -t 0 ]]; then
    read -r -s -p "Enter jwt-secret for ${ENV}: " SECRET_VAL
    echo >&2
  else
    IFS= read -r -d '' SECRET_VAL || true
    SECRET_VAL="${SECRET_VAL%$'\n'}"
  fi
else
  SECRET_VAL="$(openssl rand -hex 32)"
fi

if [[ -z "$SECRET_VAL" ]]; then
  echo "Error: secret value must not be empty." >&2
  exit 1
fi
if [[ "$SECRET_VAL" == *$'\n'* || "$SECRET_VAL" == *$'\r'* ]]; then
  echo "Error: secret value must be a single line (CR/LF not permitted)." >&2
  exit 1
fi

TMP_DIR="$(umask 077 && mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

# Single-quote YAML scalar escaping (' -> '') prevents YAML injection.
ESCAPED_SECRET="${SECRET_VAL//\'/\'\'}"
printf "jwt-secret: '%s'\n" "$ESCAPED_SECRET" > "${TMP_DIR}/config.yaml"
unset SECRET_VAL ESCAPED_SECRET

echo "Sealing secret for namespace 'podinfo-${ENV}' using kubectl context '${CURRENT_CTX}'..." >&2

kubectl create secret generic podinfo-secrets \
  --namespace "podinfo-${ENV}" \
  --from-file="config.yaml=${TMP_DIR}/config.yaml" \
  --dry-run=client \
  -o yaml \
  | kubeseal \
      --controller-name=sealed-secrets-controller \
      --controller-namespace=kube-system \
      --format yaml \
      > "${TMP_DIR}/sealed-secret.yaml"

if [[ ! -s "${TMP_DIR}/sealed-secret.yaml" ]]; then
  echo "Error: kubeseal produced an empty output file; leaving '${OUT_FILE}' untouched." >&2
  exit 1
fi

chmod 0644 "${TMP_DIR}/sealed-secret.yaml"
mv "${TMP_DIR}/sealed-secret.yaml" "$OUT_FILE"

echo "Wrote encrypted SealedSecret to ${OUT_FILE}"
