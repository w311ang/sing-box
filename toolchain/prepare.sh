# Run from the core checkout with Bash source. Only the isolated Go copy is patched.
set -euo pipefail
fork=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
export GOTOOLCHAIN=local
test "$(go env GOVERSION)" = go1.27.5
scratch=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/sfa.XXXXXXXX")
cp -R "$(go env GOROOT)" "$scratch/go"
export GOROOT="$scratch/go"
export PATH="$GOROOT/bin:$PATH"
if [[ ${STOCK_RUNTIME:-false} != true ]]; then
  git -C "$GOROOT" apply "$fork/toolchain/go-852165.patch"
fi
cp "$fork/toolchain/sfa_cpu.go.in" "$GOROOT/src/runtime/sfa_cpu.go"
export SFA_CPU_LOG=1
