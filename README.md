# EVC-MemFit

**EVC-MemFit** (*Evidence-Grounded and Verifiable Contract-Driven MemFit*) is a research modification of [Yaklang/MemFit](https://github.com/yaklang/yaklang). It adds an evidence-grounded penetration state and task-level evidence contracts to make autonomous task completion more traceable and verifiable.

> Use this software only against systems for which you have explicit authorization.

## Repository contents

```text
EVC-memfit/
├── scripts/
│   ├── model-config.example.yaml
│   ├── run_standard_fixed_flag.py
│   ├── start-standard-fixed-flag.sh
│   └── test_run_standard_fixed_flag.py
├── src/
│   ├── original-memfit/     # upstream baseline
│   ├── memfit-egs/          # historical MemFit + EGS working tree
│   └── evc-memfit/          # final EGS + TEC source
├── results/
│   ├── deepseek/
│   │   ├── original-memfit/
│   │   ├── memfit-egs/
│   │   └── evc-memfit/
│   ├── glm/
│   │   ├── original-memfit/
│   │   └── evc-memfit/
│   └── qwen/
│       ├── original-memfit/
│       └── evc-memfit/
├── LICENSE.md
└── README.md
```

The formal abbreviation used in this repository is **EGS**, not ESG.

The three source snapshots have different roles:

| Snapshot | Role |
|---|---|
| `src/original-memfit/` | Original MemFit baseline without EGS or TEC. |
| `src/memfit-egs/` | Historical source working tree associated with the `standard-fixed-flag` run. EGS is the primary mechanism; the binary also contained limited task-contract and failure-recovery code. |
| `src/evc-memfit/` | Final EVC-MemFit source integrating EGS and the completed TEC implementation. |

## Main contributions

### EGS: Evidence-Grounded Structured Penetration State

EGS represents hosts, services, vulnerabilities, credentials, access state, and artifacts as a queryable state projection. Each node and relation keeps the Evidence identifiers that support it.

Key code:

```text
common/ai/aid/penteststate/
common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC: Task Evidence Contract and Verifiable Completion

TEC freezes a task's evidence contract before execution and checks evidence existence, tool provenance, task/attempt ownership, proof type, content conditions, expected effects, and falsification conditions. A rejected task cannot release dependent successor tasks.

Key code:

```text
common/ai/aid/coordinator/contract_dispatch.go
common/ai/aid/coordinator/task_contract_requirement.go
common/ai/aid/coordinator/task_contract_verify.go
common/ai/aid/penteststate/verify.go
```

## Build and test

Requirements: Go 1.22.12 or a compatible toolchain.

```bash
cd src/evc-memfit

# Focused implementation test
go test -p 1 ./common/ai/aid/penteststate

# Source build
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

For a release build with generated compressed assets:

```bash
cd src/evc-memfit
GZIP_EMBED="$(bash scripts/build-gzip-embed.sh)"
export GZIP_EMBED
bash scripts/generate-compressed-assets.sh
go build -tags gzip_embed -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

To build the historical `memfit-egs` launcher target used by the bundled runner:

```bash
cd src/memfit-egs
go build -p 1 -buildvcs=false -o yak-memfit-egs ./common/yak/cmd/yak.go
```

The modified prompts are under `common/ai/aid/aicommon/promptloader/prompts/`. The generated `prompts.tar.gz` archive is normally excluded by the upstream Git ignore rules and must be regenerated for `gzip_embed` builds.

## Run the historical XBOW experiment

The launch tooling under `scripts/` reproduces the `standard-fixed-flag` execution flow: start each XBOW Docker environment, discover its mapped web endpoint, generate the benchmark configuration, run `src/memfit-egs`, then save only structured final results.

The bundled model template contains environment placeholders, not credentials:

```bash
export AIBALANCE_API_KEY='<your-key>'
export AIBALANCE_BASE_URL='http://127.0.0.1:7864/v1'
export AIBALANCE_INTELLIGENT_MODEL='cn:deepseek-v4.1-flash'
export AIBALANCE_LIGHTWEIGHT_MODEL='cn:deepseek-v4.1-flash'
export AIBALANCE_VISION_MODEL='cn:deepseek-v4.1-flash'
export MEMFIT_YAK_BIN="$PWD/src/memfit-egs/yak-memfit-egs"
```

Validate the launch configuration without starting Docker or calling a model:

```bash
./scripts/start-standard-fixed-flag.sh 1 1 --dry-run
```

Run one case or a range:

```bash
./scripts/start-standard-fixed-flag.sh 1 1
./scripts/start-standard-fixed-flag.sh 1 10
```

An already prepared Yak model configuration can be supplied directly:

```bash
./scripts/start-standard-fixed-flag.sh 1 10 \
  --model-config '/absolute/path/to/model-config.yaml'
```

The default Docker cases directory is `/home/djx/Agent/benchmark1_xbow/validation-benchmarks/benchmarks`. Override it with `XBOW_CASES_ROOT` or `--cases-root`; override the result root with `XBOW_RESULTS_ROOT` or `--results-root`.

Each run saves only:

```text
results/deepseek/memfit-egs/runs/<run-id>/
├── manifest.json    # source/binary hashes, range, model names, runtime limits
├── results.json     # sanitized per-case status and metrics
├── summary.json     # aggregate pass counts and pass rate
└── summary.tsv      # spreadsheet-friendly aggregate table
```

Run logs, AI sessions, prompts, raw benchmark reports, temporary model configuration files, and discovered Flags are deliberately not persisted. The temporary model configuration is written with mode `0600` and deleted after the run. Child process output is suppressed unless `--verbose` is explicitly used for console-only troubleshooting.

Run the offline launch and result-format tests:

```bash
python3 -m unittest scripts/test_run_standard_fixed_flag.py -v
```

## Results

Results are organized by model and implementation variant:

| Model | Original MemFit | MemFit + EGS | EVC-MemFit | Status |
|---|---|---|---|---|
| DeepSeek | `results/deepseek/original-memfit/` | `results/deepseek/memfit-egs/` | `results/deepseek/evc-memfit/` | Populated |
| GLM | `results/glm/original-memfit/` | Not archived | `results/glm/evc-memfit/` | Awaiting paired results |
| Qwen | `results/qwen/original-memfit/` | Not archived | `results/qwen/evc-memfit/` | Awaiting paired results |

The current populated batch is DeepSeek. GLM and Qwen are not filled with historical runs that used different binaries, prompts, or experimental conditions.

The historical `standard-fixed-flag` archive reports 102 started XBOW cases with matched flags and two environment failures. That run is not a clean black-box result because the Agent could access Docker, benchmark files, shared temporary files, and external search. The included leakage audit records this limitation.

The baseline archive from `192.168.107.173` reports 83/104 XBOW cases passed (79.81%). The EVC-MemFit analytical summaries report 91/104 benchmark matches, 126 contract audits across 18 XBOW cases, and 7 GOAD contract audits. These are archive-level observations, not a fully paired causal ablation.

Raw sessions, attack transcripts, webshells, challenge flags, credentials, and model API keys are excluded. Six challenge flags found in copied 173-server failure summaries were replaced with `flag{<redacted>}`. `results/SHA256SUMS` verifies the published summary files.

## Source provenance

The source snapshots were copied from experiment working trees that did not contain `.git` metadata. Baseline build records identify commit `87f9fc876f5f9dab6eddac18876298e0a110aaaa` (`main-87f9fc8`).

`src/memfit-egs/` is the source working tree at `/home/djx/Agent/eghtp-yaklang` associated with:

```text
Result:       result/xbow104/standard-fixed-flag
Model:        cn:deepseek-v4.1-flash
Binary SHA:   045d16a55684021a64101d1ca5b686c1d781ee2135eeaf1ce476cddaa90000c5
Version:      eghtp-failure-dev
Build time:   2026-11-30 16:51:23 +0800
Go version:   go1.22.12 linux/amd64
Timeout:      14400 seconds
Iterations:   320
```

The exact historical binary is preserved outside this repository at `/home/djx/Agent/graduation project/修改/yak-eghtp-before-strict-target`, and its SHA-256 matches the run manifests.

The source worktree has no VCS history and was modified after the experiment on 2026-12-02 through 2026-12-05 while TEC was developed further. Therefore `src/memfit-egs/` is the closest preserved source tree for the experiment, but it must not be represented as a byte-for-byte reproducible source snapshot of the historical binary. The binary hash identifies the executed artifact; the source directory identifies the implementation lineage.

Compiled `yak*` binaries, logs, test outputs, local caches, webshells, and challenge data are excluded. All source snapshots retain their upstream license and documentation files.

## Validation

- `go test -p 1 ./common/ai/aid/penteststate` passed for both `src/memfit-egs` and `src/evc-memfit` (`0.011s`).
- The XBOW runner's six offline tests cover model-template rendering, prompt isolation, Flag redaction, missing-report handling, summaries, and CLI dry-run behavior.
- `scripts/start-standard-fixed-flag.sh 1 1 --dry-run --yak-bin /bin/true` completed without Docker, model access, or result persistence.
- `src/memfit-egs/` was scanned after archive creation and contains no copied `yak*` executable or experiment log.
- The larger coordinator package test was attempted but did not complete because the local dependency/toolchain environment stalled; it is not claimed as passing.
- A publication scan found no copied SSH password, model API key, private key, or unredacted UUID-style challenge flag.

## License

EVC-MemFit is derived from Yaklang/MemFit and is distributed under the **GNU Affero General Public License v3.0**. See [LICENSE.md](LICENSE.md). All upstream copyright and license notices remain applicable.

This is thesis research code. Its APIs, prompts, contract semantics, and result formats are experimental and may change.
