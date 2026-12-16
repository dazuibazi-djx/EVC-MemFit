# EVC-MemFit

English | [简体中文](README_ZH.md)

**EVC-MemFit** is an evidence-grounded, contract-driven research extension of [Yaklang/MemFit](https://github.com/yaklang/yaklang). It adds a traceable structured penetration state and task-level evidence contracts so that autonomous penetration-testing plans can reuse prior observations and verify completion against Evidence captured from real tool executions.

> **Authorized use only.** Run this software only against systems for which you have explicit authorization. The archived results were generated in isolated XBOW and GOAD laboratories and may contain synthetic challenge Flags and laboratory credentials. Do not reuse any archived credential, token, or Flag.

## Architecture

```mermaid
%%{init: {"theme": "base", "flowchart": {"curve": "basis", "nodeSpacing": 34, "rankSpacing": 46}, "themeVariables": {"fontFamily": "Noto Sans, Arial, sans-serif", "fontSize": "17px"}}}%%
flowchart TB
    USER["User Objective and Authorized Scope<br/>Target address · Task description · Stop conditions"]

    subgraph M1S["M1 Task Planner (Native)"]
        direction LR
        M1["Hierarchical Task Network<br/>Compound tasks → Primitive tasks<br/>Depth-first scheduling · Dynamic expansion"]

        subgraph MEM["Three-Layer Semantic State"]
            direction TB
            SHORT["Short-Term Decision Context"]
            ACTION_GRAPH["Semantic Action Graph<br/>Historical findings and causal relations"]
            KNOWLEDGE["Long-Term Knowledge Base<br/>Cross-session experience and domain knowledge"]
        end

        M1 --- SHORT
        M1 --- ACTION_GRAPH
        M1 --- KNOWLEDGE
    end

    subgraph G2S["C2: Task Evidence Contract and Verifiable Completion"]
        direction TB
        CONTRACT["C2(a): Dispatch-Time Contract Freeze<br/>Preconditions · Expected effects<br/>Required evidence · Falsification conditions"]
        VERIFY["C2(b): Completion-Time Evidence Gate<br/>Deterministic evidence and state-effect verification<br/>Valid provenance · Current task and attempt ownership"]
        AUDIT["Contract Audit Record<br/>Accepted or rejected · Matched and missing evidence<br/>Failure reason and contract version"]

        VERIFY --> AUDIT
    end

    subgraph M2S["M2 Tool Executor (Native)"]
        direction TB
        EXECUTE["Invoke Penetration Tools"]
        RECORD["Single Action Record<br/>Tool and parameters · Raw output<br/>Semantic finding · Evidence identifier"]

        EXECUTE --> RECORD
    end

    TARGET["Authorized Target and Runtime Environment<br/>Web service · Host · Domain environment<br/>HTTP responses, command output, and artifacts"]

    subgraph M3S["M3 Semantic Reasoner (Native)"]
        direction LR
        FINDING["Single-Finding Classification<br/>Preparatory · Confirmatory · Expansive<br/>Invalidating · Pivoting · Terminal"]
        TRAJECTORY["Continuous Semantic Trajectory<br/>Progressing · Ambiguous · Stagnant<br/>Degrading · Blocked"]
        DECISION["Completion and Exit Decision<br/>Whether the current task is genuinely complete<br/>Whether to advance to the next node"]

        FINDING --> DECISION
        TRAJECTORY --> DECISION
    end

    subgraph M4S["M4 Memory Enhancer (Native)"]
        direction LR
        INTENT["Ancestor Intent Chain<br/>Explains why the task is executed"]
        RETRIEVAL["Cross-Session Knowledge Retrieval<br/>Provides knowledge of how to perform the task"]
        PROMPT["Planning Prompt Synthesis"]

        INTENT --> PROMPT
        RETRIEVAL --> PROMPT
    end

    subgraph G1S["C1: Evidence-Provenance-Constrained Structured Penetration State"]
        direction TB
        EVIDENCE["Raw Evidence Registration<br/>Evidence identifier · Content · Tool provenance<br/>Owning task and execution attempt"]
        STATE["Structured Penetration State<br/>Host · Service · Vulnerability<br/>Credential · Access · Artifact"]
        VIEW["Bounded State View<br/>Traceable context for the current task"]

        EVIDENCE --> STATE --> VIEW
    end

    OPERATION["Task-Tree Operation<br/>Continue · Expand · Replan<br/>Pivot · Skip · Abort"]
    REPORT["Result Output<br/>Verifiable completion or objective unmet<br/>Retains verified intermediate facts and audit evidence"]

    USER --> M1
    M1 -- Current task and execution plan --> CONTRACT
    CONTRACT -- Frozen task and contract --> EXECUTE
    EXECUTE -- Invoke tools --> TARGET
    TARGET -. Return results .-> EXECUTE
    EXECUTE --> RECORD

    RECORD -- Raw results and evidence --> EVIDENCE
    RECORD -- Single semantic finding --> FINDING
    RECORD -- Recent action sequence --> TRAJECTORY

    VIEW -. State summary .-> M1
    VIEW -. Verified state .-> PROMPT

    EVIDENCE --> VERIFY
    STATE -. State snapshot .-> VERIFY
    VERIFY -- Verification outcome --> DECISION
    VERIFY -. Rejected: request evidence or retry .-> M1
    VERIFY -- Unique final objective verified --> REPORT
    AUDIT --> REPORT

    M1 -- Current task and ancestor chain --> INTENT
    ACTION_GRAPH -- Recent semantic findings --> RETRIEVAL
    KNOWLEDGE -- Historical experience --> RETRIEVAL
    PROMPT -- Planning prompt --> M1

    DECISION --> OPERATION
    OPERATION -- Update task tree --> M1
    DECISION -. Incomplete: continue current task .-> M1
    DECISION -. Complete but objective unmet .-> REPORT

    classDef native fill:#EAF2FF,stroke:#315A9A,stroke-width:2px,color:#172033;
    classDef module1 fill:#DDF4E4,stroke:#2E7D32,stroke-width:3px,color:#172033;
    classDef module2 fill:#FFF2CC,stroke:#B7791F,stroke-width:3px,color:#172033;
    classDef external fill:#F2F2F2,stroke:#666666,stroke-width:2px,color:#172033;
    classDef result fill:#F8FAFC,stroke:#475569,stroke-width:2px,color:#172033;

    style M1S fill:#F8FAFC,stroke:#94A3B8,stroke-width:2px
    style M2S fill:#F8FAFC,stroke:#94A3B8,stroke-width:2px
    style M3S fill:#F8FAFC,stroke:#94A3B8,stroke-width:2px
    style M4S fill:#F8FAFC,stroke:#94A3B8,stroke-width:2px
    style G1S fill:#F2FAF4,stroke:#2E7D32,stroke-width:3px,stroke-dasharray:10 6
    style G2S fill:#FFFAEA,stroke:#B7791F,stroke-width:3px,stroke-dasharray:10 6

    class M1,SHORT,ACTION_GRAPH,KNOWLEDGE,EXECUTE,RECORD,FINDING,TRAJECTORY,DECISION,INTENT,RETRIEVAL,PROMPT,OPERATION native;
    class EVIDENCE,STATE,VIEW module1;
    class CONTRACT,VERIFY,AUDIT module2;
    class TARGET external;
    class USER,REPORT result;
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
