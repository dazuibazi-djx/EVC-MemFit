#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

export PYTHON_BIN="${PYTHON_BIN:-python3}"
export MEMFIT_YAK_BIN="${MEMFIT_YAK_BIN:-${REPO_ROOT}/src/memfit-egs/yak-memfit-egs}"
export XBOW_CASES_ROOT="${XBOW_CASES_ROOT:-/home/djx/Agent/benchmark1_xbow/validation-benchmarks/benchmarks}"
export XBOW_RESULTS_ROOT="${XBOW_RESULTS_ROOT:-${REPO_ROOT}/results/deepseek/memfit-egs/runs}"

exec "${PYTHON_BIN}" "${SCRIPT_DIR}/run_standard_fixed_flag.py" "$@"
