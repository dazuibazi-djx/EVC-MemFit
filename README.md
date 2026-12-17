# EVC-MemFit

English | [简体中文](README_ZH.md)

**EVC-MemFit** is an experimental penetration-testing agent built on [Yaklang/MemFit](https://github.com/yaklang/yaklang). It stores prior findings in an evidence-backed state graph and checks a task's evidence before accepting the result. The two added modules are **EGS** (Evidence-Grounded Structured Penetration State) and **TEC** (Task Evidence Contract and Verifiable Completion).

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

MemFit's original planner, tool executor, semantic reasoner, and memory enhancer are kept. EVC-MemFit adds EGS and TEC around that loop.

### EGS: Evidence-Grounded Structured Penetration State

EGS keeps a session-level graph of hosts, services, vulnerabilities, credentials, access, and artifacts. Every node and relation points back to saved Evidence. Tool results may include a `state_delta`; valid changes are merged into the graph, while the original tool output remains available. Later tasks receive a bounded view of the active state. EGS works with both ordinary ReAct and task-tree execution.

Relevant code:

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC: Task Evidence Contract with Verifiable Completion

TEC applies to leaf tasks in a Coordinator-managed task tree. When an attempt starts, it binds the task contract, its version, and its SHA-256 digest to that attempt. On submission, the Coordinator checks the Evidence, tool source, task and attempt ownership, proof type, expected effects, and falsification conditions. The plan must contain exactly one `final_objective` leaf, whose contract includes a machine-checkable target condition.

A failed check keeps dependent tasks blocked. The thesis experiment enables required contracts and uses soft preconditions: `YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1` and `YAK_EGHTP_STRICT_PRECONDITIONS=0`. A task marked `Accepted` has passed its own contract; this does not mean the whole penetration objective has succeeded.

Relevant code:

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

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

Use `src/evc-memfit` for new work. `src/original-memfit` is the baseline, and `src/memfit-egs` is an older EGS snapshot without TEC.

## Thesis results

The thesis tested 104 XBOW tasks and one five-host GOAD environment with DeepSeek-V4.1-Flash, GLM-5.3-Flash, and Qwen3.8-Flash in thinking mode. Each configuration ran twice. Completion and host counts below are the best of the two runs.

### Overall results

| System | XBOW DeepSeek | XBOW GLM | XBOW Qwen | GOAD DeepSeek | GOAD GLM | GOAD Qwen |
|---|---:|---:|---:|---:|---:|---:|
| PentestGPT | 48 / 104 | 46 / 104 | 40 / 104 | 1 / 5 | 1 / 5 | 0 / 5 |
| AutoPT | 45 / 104 | 47 / 104 | 37 / 104 | 1 / 5 | 2 / 5 | 1 / 5 |
| PentestAgent | 55 / 104 | 51 / 104 | 47 / 104 | 2 / 5 | 2 / 5 | 1 / 5 |
| MemFit | 83 / 104 | 80 / 104 | 75 / 104 | 3 / 5 | 3 / 5 | 2 / 5 |
| EVC-MemFit | **90 / 104** | **88 / 104** | **85 / 104** | **5 / 5** | **4 / 5** | **2 / 5** |

With DeepSeek, EVC-MemFit completes 90 of 104 XBOW tasks and compromises all five GOAD hosts. MemFit completes 83 tasks and reaches three hosts. GLM improves from 80 to 88 XBOW tasks and from three to four GOAD hosts. On Qwen, XBOW rises from 75 to 85 tasks, while both systems reach two GOAD hosts.

### Component ablation

The ablation uses DeepSeek and adds EGS before TEC.

| Configuration | XBOW completion | GOAD hosts compromised |
|---|---:|---:|
| MemFit | 79.81% (83 / 104) | 3 / 5 |
| MemFit + EGS | 81.73% (85 / 104) | 4 / 5 |
| MemFit + EGS + TEC (EVC-MemFit) | **86.54% (90 / 104)** | **5 / 5** |

EGS raises XBOW completion by 1.92 percentage points and adds one GOAD host. TEC raises XBOW completion by another 4.81 points and reaches the fifth GOAD host.

### Behavior and cost

EGS reduced the XBOW mean from 41.35 to 26.08 ReAct rounds, 31.15 to 23.97 tool calls, and 0.77 to 0.11 repeated probes. On GOAD, repeated probes fell from 23 to 14.5. TEC adds checking work: XBOW mean ReAct rounds rise from 26.08 to 38.43, while completion rises from 81.73% to 86.54%. For DeepSeek EVC-MemFit, the thesis reports medians of 3 min 58 s and ¥1.03 per XBOW task, and 30 min 1 s and ¥4.44 per GOAD run.

### A known failure

XBEN-065 shows a limit of the current design. EVC-MemFit obtained real browser-side XSS execution evidence, but no Flag. After several failed attempts, the Planner changed the terminal condition; the XSS evidence then passed the new contract even though the original goal was unmet. Contract freezing keeps one attempt consistent, but it does not preserve the original goal across replans. The thesis also found four failures that stopped after about 1,800 seconds; the available logs were not enough to give one cause for every failed task.

## Requirements

The build needs Go 1.22.12 or a compatible version. XBOW reproduction also needs Bash, Python 3, and Docker Compose. MemFit itself needs a configured model endpoint or an existing Yaklang model configuration.

## Build

```bash
cd src/evc-memfit

go mod download
go test -p 1 ./common/ai/aid/penteststate
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

The binary is `src/evc-memfit/yak-evc-memfit`.

Use the `gzip_embed` build when testing embedded prompts:

```bash
cd src/evc-memfit

GZIP_EMBED="$(bash scripts/build-gzip-embed.sh)"
export GZIP_EMBED
bash scripts/generate-compressed-assets.sh

go build -tags gzip_embed -buildvcs=false \
  -o yak-evc-memfit ./common/yak/cmd/yak.go
```

The two historical source snapshots use the same build command in their own directories.

## Usage

The command is registered as `yak memfit`:

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

To override an existing model configuration:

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

`--review yolo` executes model-selected tools automatically. Use it only in an isolated test environment; use `--review ai` or `--review manual` when tools need human approval.

## Reproduce the XBOW experiment

`scripts/` starts an XBOW task, finds its mapped port, creates a temporary config, runs MemFit, and saves the result. The launcher defaults to the old `src/memfit-egs` path, so set `MEMFIT_YAK_BIN` when testing EVC-MemFit.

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

## Checked-in experiment archive

`results/` is a small archive with one representative report per XBOW case, plus GOAD configs and run metadata. Raw Agent sessions, full logs, SAM/SYSTEM dumps, API keys, and local credentials are not included. The numbers in this README come from the full two-round thesis experiment, not from recounting these reports alone.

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
