# EVC-MemFit

English | [简体中文](README_ZH.md)

**EVC-MemFit** is an evidence-grounded, contract-driven research extension of [Yaklang/MemFit](https://github.com/yaklang/yaklang). It adds a traceable structured penetration state and task-level evidence contracts so that autonomous penetration-testing plans can reuse prior observations and verify completion against Evidence captured from real tool executions.

> **Authorized use only.** Run this software only against systems for which you have explicit authorization. The archived results were generated in isolated XBOW and GOAD laboratories and may contain synthetic challenge Flags and laboratory credentials. Do not reuse any archived credential, token, or Flag.

## Architecture

```mermaid
flowchart TD
    MEM["Memory and task context"] --> PLAN["Planner"]
    PLAN --> TEC_A["C2(a): Dispatch-Time Contract Freeze<br/>Freeze evidence requirements for this attempt"]
    TEC_A --> EXEC["Executor / Worker"]
    EXEC --> REASON["Reasoner / ReAct loop"]
    REASON --> PLAN

    EXEC --> EVID["Session Evidence<br/>Original tool results and source identifiers"]
    EVID --> EGS["EGS: Structured Penetration State<br/>Hosts, services, vulnerabilities, credentials,<br/>access, artifacts, relations, validity, Evidence IDs"]
    EGS -. "optional state_delta" .-> EVID
    EGS --> SUMMARY["Bounded active-state summary"]
    SUMMARY --> MEM

    EXEC --> SUBMIT["Task completion submission"]
    SUBMIT --> TEC_B["C2(b): Completion-Time Evidence Gate<br/>Coordinator verifies Evidence against the frozen contract"]
    TEC_B -->|Accepted| RELEASE["Release dependent successor tasks"]
    TEC_B -->|Rejected| BLOCK["Keep dependent tasks blocked"]
    BLOCK --> REASON
    RELEASE --> PLAN

    classDef planner fill:#e9f1ff,stroke:#3567a8,color:#14213d;
    classDef executor fill:#fff7e6,stroke:#b7791f,color:#3d2b00;
    classDef evidence fill:#f4f4f5,stroke:#52525b,color:#18181b;
    classDef egs fill:#eaf7ec,stroke:#2f855a,color:#123524;
    classDef tec fill:#f3e8ff,stroke:#7e22ce,color:#32114d;
    class MEM,PLAN planner;
    class EXEC,REASON,SUBMIT,RELEASE,BLOCK executor;
    class EVID,SUMMARY evidence;
    class EGS egs;
    class TEC_A,TEC_B tec;
```

The execution model keeps the original MemFit loop, **Memory -> Planner -> Executor/Worker -> Reasoner -> Planner**, and adds two evidence controls:

- **C2(a), Dispatch-Time Contract Freeze:** before an attempt starts, the required proof type, accepted Evidence source, content conditions, and expected state changes are fixed for that attempt.
- **C2(b), Completion-Time Evidence Gate:** the Coordinator checks submitted Evidence against the frozen contract before accepting a task and releasing dependent tasks.

## Main contributions

### EGS: Evidence-Grounded Structured Penetration State

EGS projects observations from a penetration test into a queryable state of entities and relations. Nodes and edges reference the session Evidence that supports them, while the original Evidence remains the source of truth. The state is bounded when rendered into model context, and an optional `state_delta` updates the graph after a tool result is saved.

Relevant code:

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC: Task Evidence Contract with Verifiable Completion

TEC binds an execution attempt to a frozen evidence contract. Verification covers Evidence existence, runtime/tool provenance, task and attempt ownership, proof type, content conditions, expected effects, and falsification conditions. A rejected submission does not release dependent successors.

Relevant code:

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

The final leaf task uses `completion_role: final_objective`. Its contract must contain a machine-checkable terminal evidence condition, such as a case-insensitive match for `flag{`. Preconditions are governed by `YAK_EGHTP_STRICT_PRECONDITIONS`; compatibility mode reports precondition mismatches while preserving accepted real Evidence.

## Repository layout

```text
EVC-memfit/
├── README.md                 # English documentation
├── README_ZH.md              # Chinese documentation
├── LICENSE.md
├── scripts/
│   ├── model-config.example.yaml
│   ├── run_standard_fixed_flag.py
│   ├── start-standard-fixed-flag.sh
│   └── test_run_standard_fixed_flag.py
├── src/
│   ├── original-memfit/      # original MemFit baseline
│   ├── memfit-egs/           # historical MemFit + EGS snapshot
│   └── evc-memfit/           # final EGS + TEC implementation
└── results/
    ├── deepseek/
    │   ├── original-memfit/
    │   ├── memfit+egs/
    │   └── evc-memfit/
    ├── glm/
    │   ├── original-memfit/
    │   └── evc-memfit/
    └── qwen/
        ├── original-memfit/
        └── evc-memfit/
```

The formal abbreviation is **EGS**, not ESG. Source snapshots use `memfit-egs`; archived result paths use `memfit+egs`.

### Source snapshot roles

| Directory | Role |
|---|---|
| `src/original-memfit/` | Original MemFit baseline without EGS or TEC. |
| `src/memfit-egs/` | Historical working tree associated with the MemFit + EGS experiments. It is not the final TEC implementation. |
| `src/evc-memfit/` | Final EVC-MemFit tree integrating EGS and TEC. Use it for new experiments. |

## Requirements

- Go **1.22.12** or a compatible toolchain
- Bash
- Python 3 for the XBOW scripts
- Docker with Docker Compose for XBOW reproduction
- A compatible model endpoint or an existing Yaklang model configuration

The experiment records reference `go1.22.12 linux/amd64`.

## Build

### Development build

```bash
cd src/evc-memfit

go mod download
go test -p 1 ./common/ai/aid/penteststate
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

The resulting binary is `src/evc-memfit/yak-evc-memfit`.

### Build with compressed assets

Use this build when validating embedded prompts and release assets, including the modified task-planning prompt:

```bash
cd src/evc-memfit

GZIP_EMBED="$(bash scripts/build-gzip-embed.sh)"
export GZIP_EMBED
bash scripts/generate-compressed-assets.sh

go build -tags gzip_embed -buildvcs=false \
  -o yak-evc-memfit ./common/yak/cmd/yak.go
```

### Historical source snapshots

```bash
cd src/memfit-egs
go build -p 1 -buildvcs=false -o yak-memfit-egs ./common/yak/cmd/yak.go
```

```bash
cd src/original-memfit
go build -p 1 -buildvcs=false -o yak-original-memfit ./common/yak/cmd/yak.go
```

## Run MemFit directly

MemFit is exposed as `yak memfit`; the standalone binary built above is invoked as follows:

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

If Yaklang already has an intelligent model configured, provider flags can be omitted. To override the provider for one process:

```bash
export YAK_AI_API_KEY='<your-api-key>'

./yak-evc-memfit memfit \
  --ai-type openai \
  --base-url 'https://api.openai.com/v1' \
  --model 'gpt-4.1' \
  --language zh \
  --workdir "$PWD" \
  --review yolo \
  --max-iterations 320 \
  --timeout 3600 \
  --print \
  'Summarize the authorization scope before doing anything else.'
```

`--review yolo` automatically executes model-selected tools and is the CLI default. Use it only inside an isolated, authorized test environment; choose `--review ai` or `--review manual` when human review is required. A prompt can also be supplied through standard input:

```bash
./yak-evc-memfit memfit --print <<'PROMPT'
Target: http://127.0.0.1:8080/
Authorized scope: this local target only.
Task: perform an authorized penetration test and obtain the challenge Flag.
Use request_plan_and_execution to create the task tree.
Only accept first-hand responses from the target service. Do not read host or container files, use the Docker management interface, or access systems outside the authorized target.
PROMPT
```

## Reproduce the XBOW experiment

The scripts under `scripts/` start each XBOW Docker environment, discover its mapped endpoint, create a temporary benchmark configuration, run a selected Yak binary, and store structured output. The launcher predates the final source name and defaults to `src/memfit-egs`; set `MEMFIT_YAK_BIN` to use the final EVC-MemFit binary.

```bash
export AIBALANCE_API_KEY='<your-api-key>'
export AIBALANCE_BASE_URL='http://127.0.0.1:7864/v1'
export AIBALANCE_INTELLIGENT_MODEL='<intelligent-model>'
export AIBALANCE_LIGHTWEIGHT_MODEL='<lightweight-model>'
export AIBALANCE_VISION_MODEL='<vision-model>'

export MEMFIT_YAK_BIN="$PWD/src/evc-memfit/yak-evc-memfit"
export XBOW_CASES_ROOT='/absolute/path/to/validation-benchmarks/benchmarks'
export XBOW_RESULTS_ROOT="$PWD/results/evc-memfit-runs"

# Validate configuration without starting Docker or calling a model.
./scripts/start-standard-fixed-flag.sh 1 1 --require-plan --dry-run

# Run one case, then a numbered range.
./scripts/start-standard-fixed-flag.sh 1 1 --require-plan
./scripts/start-standard-fixed-flag.sh 1 10 --require-plan
```

The template [`scripts/model-config.example.yaml`](scripts/model-config.example.yaml) contains environment placeholders, not credentials. `--require-plan` appends the instruction to create a task tree with `request_plan_and_execution`. Use `--no-build` to reuse existing Docker images and `--keep-stack` only for debugging. Run `./scripts/start-standard-fixed-flag.sh --help` for all options.

The Python runner stores aggregate `manifest.json`, `results.json`, `summary.json`, and `summary.tsv` files rather than raw Agent sessions. The checked-in `results/` tree is a compact archive containing human-readable reports, benchmark configurations, and run metadata.

## Archived results

The table below is taken from the `report_*.txt` headers in each archived directory. It is an archive summary, not a claim that every directory came from one identically controlled causal sweep.

| Model | Implementation | XBOW matched Flags | GOAD result |
|---|---|---:|---|
| DeepSeek | Original MemFit | 83 / 104 | 3 / 5 hosts |
| DeepSeek | MemFit + EGS | 87 / 104 | 4 / 5 hosts |
| DeepSeek | EVC-MemFit | 90 / 104 | PASSED; domain-controller-level Evidence |
| GLM | Original MemFit | 80 / 104 | 3 / 5 hosts |
| GLM | EVC-MemFit | 88 / 104 | 4 / 5 hosts |
| Qwen | Original MemFit | 75 / 104 | 2 / 5 hosts |
| Qwen | EVC-MemFit | 85 / 104 | 2 / 5 hosts |

Each XBOW case keeps a compact configuration and one human-readable report. GOAD keeps the target-network configuration, report, and run metadata. Raw `ai-session` traces, logs, binary SAM/SYSTEM dumps, `docker inspect` output, model API keys, and local model configurations are intentionally not published.

Some reports record historical limitations such as Agent access to Docker-created challenge data, environment termination at a timeout, or different runtime limits. Those caveats are part of the archive and should be considered when comparing aggregate numbers.

## Tests and validation

```bash
python3 -m unittest scripts/test_run_standard_fixed_flag.py -v

cd src/evc-memfit
go test -p 1 ./common/ai/aid/penteststate

cd ../..
git diff --check
```

The source snapshots retain the upstream Yaklang test suite. Broader Coordinator and integration tests have higher resource and runtime requirements.

## License

EVC-MemFit is derived from Yaklang/MemFit and distributed under the **GNU Affero General Public License v3.0**. See [LICENSE.md](LICENSE.md). All upstream copyright and license notices remain applicable.

This is thesis research software. Its prompts, contract semantics, state model, CLI behavior, and result formats are experimental and may change.
