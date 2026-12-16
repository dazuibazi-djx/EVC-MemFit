# EVC-MemFit

English | [简体中文](README_ZH.md)

**EVC-MemFit: An Automated Penetration-Testing Framework Driven by Evidence-Grounded State and Verifiable Contracts** is a research extension of [Yaklang/MemFit](https://github.com/yaklang/yaklang). It adds a traceable structured penetration state and task-level evidence contracts so that autonomous penetration-testing plans can reuse prior observations and verify completion against Evidence captured from real tool executions.

This documentation follows the final thesis evaluation dated 2026-12-16. The formal abbreviations are **EGS** (Evidence-Grounded Structured Penetration State) and **TEC** (Task Evidence Contract and Verifiable Completion). Earlier notes sometimes used “ESG”; that spelling is incorrect.

> **Authorized use only.** Run this software only against systems for which you have explicit authorization. The archived results were generated in isolated XBOW and GOAD laboratories and may contain synthetic challenge Flags and laboratory credentials. Do not reuse any archived credential, token, or Flag.

## Motivation

The final thesis starts from two failure modes observed in long autonomous penetration tests: accumulated tool output makes earlier findings difficult to relocate and reuse, while completion decisions without fixed evidence requirements allow local misjudgements to propagate through task dependencies.

Its historical analysis covers 316 deduplicated MemFit XBOW sessions over 104 tasks. Repeated probes occurred in 175 sessions (`55.38%`). Among 1,902 audited task-result records, 219 (`11.51%`) contained evidence anomalies, and 36 dependency edges had prerequisites without their own task tool records. These observations motivate maintaining an explicit, evidence-linked state and checking task acceptance before successor release.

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

The native MemFit execution loop is retained:

- **M1 Planner:** decomposes a compound objective into a hierarchical task network and expands it during execution.
- **M2 Tool Executor:** invokes penetration-testing tools and records each action, its raw result, and its semantic finding.
- **M3 Semantic Reasoner:** classifies individual findings and the continuous execution trajectory, then informs continue/exit decisions.
- **M4 Memory Enhancer:** supplies the ancestor-intent chain, cross-session knowledge, and synthesized planning context.

EVC-MemFit adds two evidence controls:

- **C2(a), Dispatch-Time Contract Freeze:** before an attempt starts, the current contract version and SHA-256 summary are bound to that attempt. The contract specifies completion role, preconditions, expected effects, required Evidence, and falsification conditions.
- **C2(b), Completion-Time Evidence Gate:** the Coordinator rechecks the contract digest and validates Evidence existence, runtime provenance, task and attempt ownership, proof type, target-content matching, expected effects, and falsification conditions before accepting an attempt.

## Main contributions

### EGS: Evidence-Grounded Structured Penetration State

EGS projects observations from a penetration test into a session-scoped, queryable state of entities and relations. It can be used by ordinary ReAct execution as well as task-tree execution and is not conditional on generating a task tree. The implementation defines Host, Service, Vulnerability, Credential, Access, and Artifact nodes plus typed relations such as `has_port`, `runs_service`, `has_vulnerability`, `authenticates`, `accesses`, and `contains`. Every node and relation must retain a non-empty set of Evidence identifiers.

Raw Evidence remains the source of truth. A saved tool result can optionally carry a `state_delta`; the system validates and merges the delta under a lock, preserves prior provenance, and retains invalidated objects for audit. A bounded, deterministically ordered active-state view is then exposed to later tasks, while full evidence and the complete state snapshot remain available for verification.

Relevant code:

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC: Task Evidence Contract with Verifiable Completion

TEC treats each executable leaf under Coordinator-managed task-tree execution as an acceptance unit. In forced-contract mode, every leaf must declare an Evidence contract, and exactly one executable leaf must have `completion_role: final_objective`. That terminal contract must contain a machine-checkable `content_contains` condition.

Contract verification separates hard failures from sufficiency warnings. Missing Evidence, absent tool provenance, wrong task ownership, Evidence from another attempt, proof-type mismatch, changed contract digest, or a hit falsification condition causes rejection. For terminal tasks, missing target content is also a hard failure. Finer tool-name, intermediate content, `min_count`, and expected-effect mismatches may remain warnings for non-terminal tasks.

A rejected submission does not release dependent tasks that are waiting on it. The final thesis uses `YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1` and soft preconditions, `YAK_EGHTP_STRICT_PRECONDITIONS=0`: an unmet contract precondition is reported to the Planner but does not by itself block dispatch. DAG predecessor acceptance is always a dispatch constraint. Strict precondition mode was not part of the reported ablation.

Relevant code:

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

`Accepted` means that one task attempt passed its own frozen contract and the existing review rules. It does not prove that the Planner's contract captured every real task requirement, and it does not by itself prove that the overall penetration objective succeeded.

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

## Evaluation reported in the final thesis

The study evaluates 104 XBOW Web-security tasks and a five-host GOAD Active Directory environment. It uses DeepSeek-V4.1-Flash (`deepseek-v4-1-flash-261017`), GLM-5.3-Flash, and Qwen3.8-Flash in thinking mode with sampling temperature `0.1`. MemFit, MemFit+EGS, and EVC-MemFit were each run for two rounds; each round contained all 104 XBOW tasks and one complete GOAD run. Task-completion and host-compromise results report the best of the two rounds, while execution-behavior metrics report the two-round average.

### Overall results

The following counts are reported in the final thesis. PentestGPT, AutoPT, and PentestAgent use their own execution pipelines and tool integrations, so their comparison with EVC-MemFit is not a controlled attribution of the EGS/TEC gain.

| System | XBOW DeepSeek | XBOW GLM | XBOW Qwen | GOAD DeepSeek | GOAD GLM | GOAD Qwen |
|---|---:|---:|---:|---:|---:|---:|
| PentestGPT | 48 / 104 | 46 / 104 | 40 / 104 | 1 / 5 | 1 / 5 | 0 / 5 |
| AutoPT | 45 / 104 | 47 / 104 | 37 / 104 | 1 / 5 | 2 / 5 | 1 / 5 |
| PentestAgent | 55 / 104 | 51 / 104 | 47 / 104 | 2 / 5 | 2 / 5 | 1 / 5 |
| MemFit | 83 / 104 | 80 / 104 | 75 / 104 | 3 / 5 | 3 / 5 | 2 / 5 |
| EVC-MemFit | **90 / 104** | **88 / 104** | **85 / 104** | **5 / 5** | **4 / 5** | **2 / 5** |

With DeepSeek, the best XBOW completion rate rises from `79.81%` for MemFit to `86.54%` for EVC-MemFit: `+6.73` percentage points and `+8.43%` relative. EVC-MemFit compromised all five GOAD hosts in both runs, whereas MemFit's best result was three hosts. With GLM, the corresponding XBOW rates are `76.92%` and `84.62%`; with Qwen, EVC-MemFit improves XBOW completion from 75 to 85 tasks, while both systems compromise two GOAD hosts.

### Component ablation

The ablation is a progressive DeepSeek experiment. TEC is added after EGS because some contract state assertions read the structured state snapshot.

| Configuration | XBOW completion | GOAD hosts compromised |
|---|---:|---:|
| MemFit | 79.81% (83 / 104) | 3 / 5 |
| MemFit + EGS | 81.73% (85 / 104) | 4 / 5 |
| MemFit + EGS + TEC (EVC-MemFit) | **86.54% (90 / 104)** | **5 / 5** |

EGS adds `+1.92` percentage points on XBOW and one GOAD host. TEC then adds a further `+4.81` percentage points on XBOW and raises GOAD from four to five hosts.

### Execution behavior

These values are averages over two runs. XBOW metrics are per task; GOAD metrics are per complete environment run.

| Metric | MemFit | MemFit + EGS | Change |
|---|---:|---:|---:|
| XBOW mean ReAct decision rounds | 41.35 | 26.08 | −15.27 (−36.93%) |
| XBOW mean tool calls | 31.15 | 23.97 | −7.18 (−23.05%) |
| XBOW mean repeated probes | 0.77 | 0.11 | −0.66 (−85.71%) |
| XBOW mean Evidence reuse | — | 0.43 | — |
| GOAD mean ReAct decision rounds | 95 | 89 | −6 (−6.32%) |
| GOAD mean tool calls | 84 | 69 | −15 (−17.86%) |
| GOAD mean repeated probes | 23 | 14.5 | −8.5 (−36.96%) |
| GOAD mean Evidence reuse | — | 3.5 | — |

Adding TEC increases verification work and also raises completion, so the two stages have different cost profiles:

| Metric | MemFit + EGS | EVC-MemFit | Change |
|---|---:|---:|---:|
| XBOW mean ReAct decision rounds | 26.08 | 38.43 | +12.35 (+47.35%) |
| XBOW mean tool calls | 23.97 | 30.68 | +6.71 (+27.99%) |
| XBOW mean contract checks | — | 7.00 | — |
| XBOW mean hard-rejected submissions | — | 2.03 | — |
| XBOW mean blocked/delayed successor tasks | — | 0.23 | — |
| XBOW mean rejection-triggered retries/replans | — | 0.44 | — |
| GOAD mean ReAct decision rounds | 89 | 126 | +37 (+41.57%) |
| GOAD mean tool calls | 69 | 101 | +32 (+46.38%) |
| GOAD mean contract checks | — | 8.5 | — |
| GOAD mean hard-rejected submissions | — | 3 | — |
| GOAD mean blocked/delayed successor tasks | — | 2 | — |
| GOAD mean rejection-triggered retries/replans | — | 3 | — |

A rejection counts one submission, whereas a retry/replan counts a triggered event and a blocked successor counts a deduplicated task. These values are not one-to-one. A rejection does not terminate a branch; repeated identical failure without evidence or state progress may eventually exhaust the no-progress budget and produce `objective_unmet`.

### Runtime and API cost

For DeepSeek EVC-MemFit, the final thesis reports medians of `3 min 58 s` and `¥1.03` per XBOW task, and `30 min 1 s` and `¥4.44` per complete GOAD run. These measurements describe resource consumption; they do not establish the relative overhead against original MemFit.

### Capability boundary

XBEN-065 demonstrates goal semantic drift across replanning versions. EVC-MemFit obtained genuine browser-side script-execution Evidence, and the initial terminal contract required Flag Evidence. After unsuccessful attempts, the Planner replanned and changed the terminal acceptance condition; the XSS proof then satisfied the updated contract even though the required Flag had not been obtained. Contract freeze preserves consistency within one attempt, but the current design does not preserve the original objective's acceptance meaning across contract versions.

The thesis also analyzed 14 failed XBOW samples. Four stopped after roughly 1,800 seconds. The retained records were not sufficient to determine a single primary cause for every failure, and timeout behavior is distinct from contract acceptance behavior.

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

## Checked-in experiment archive

The `results/` tree is a compact archive, not the complete raw dataset behind every two-round aggregate in the thesis. It retains selected human-readable reports, benchmark configurations, and run metadata so that representative successful and failed trajectories can be inspected without publishing hundreds of gigabytes of Agent sessions.

In particular:

- each XBOW case keeps a compact configuration and one representative human-readable report;
- GOAD keeps the target-network configuration, report, and run metadata;
- raw `ai-session` traces, full logs, binary SAM/SYSTEM dumps, `docker inspect` output, API keys, and local model credentials are intentionally excluded;
- the thesis-wide headline counts and behavior metrics are those reproduced in the evaluation section above, not a recomputation from the compact archive alone;
- historical reports may record environment-specific limitations such as timeout termination or unusual task timing. Those records are useful for failure analysis, but they should not be silently converted into additional aggregate samples.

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
