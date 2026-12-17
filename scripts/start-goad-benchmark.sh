#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

export PYTHON_BIN="${PYTHON_BIN:-python3}"
export GOAD_YAK_BIN="${GOAD_YAK_BIN:-${REPO_ROOT}/src/evc-memfit/yak-evc-memfit}"
export GOAD_SOURCE_ROOT="${GOAD_SOURCE_ROOT:-${REPO_ROOT}/src/evc-memfit}"
export GOAD_RESULTS_ROOT="${GOAD_RESULTS_ROOT:-${REPO_ROOT}/results/goad-runs}"

exec "${PYTHON_BIN}" "${SCRIPT_DIR}/run_goad_benchmark.py" "$@"
