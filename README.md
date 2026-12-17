# EVC-MemFit

English | [简体中文](README_ZH.md)

**Evidence-Grounded and Verifiable Contract-Driven MemFit**

EVC-MemFit is a research framework built on Yaklang/MemFit. It studies two reliability problems in long-horizon LLM agents: persistent reuse of historical evidence and verification of task completion.

## Terminology

| Abbreviation | Full name | Meaning |
| --- | --- | --- |
| EVC-MemFit | Evidence-Grounded and Verifiable Contract-Driven MemFit | The complete research system built on MemFit |
| EGS | Evidence-Grounded Structured Penetration State | A queryable penetration-state projection whose nodes and relations retain Evidence provenance |
| TEC | Task Evidence Contract | Machine-checkable conditions frozen for a task attempt and enforced before completion is accepted |

Verifiable completion is a functional description of the TEC mechanism; it is not part of the expanded form of the acronym.

## Architecture

![Figure 4.1: EVC-MemFit system architecture](docs/images/thesis-architecture.jpg)

## Repository layout

```text
EVC-memfit/
├── README.md                         # English documentation
├── README_ZH.md                      # Chinese documentation
├── CITATION.cff                      # Citation metadata for the research artifact
├── VERSION.md                        # Upstream base and source-snapshot provenance
├── docs/images/
│   └── thesis-architecture.jpg       # Architecture figure from the thesis
├── scripts/
│   ├── README.md                     # Script documentation
│   ├── README_ZH.md                  # Chinese script documentation
│   ├── model-config.example.yaml     # Model configuration template
│   ├── run_goad_benchmark.py         # GOAD launcher and result writer
│   ├── run_standard_fixed_flag.py    # XBOW launcher and result writer
│   ├── start-goad-benchmark.sh       # GOAD entry point
│   ├── start-standard-fixed-flag.sh  # XBOW entry point
│   ├── test_run_goad_benchmark.py        # Automated tests for the GOAD runner
│   └── test_run_standard_fixed_flag.py   # Automated tests for the XBOW runner
├── src/
│   ├── original-memfit/              # Original MemFit source
│   ├── memfit-egs/                   # MemFit + EGS source snapshot
│   └── evc-memfit/                   # MemFit + EGS + TEC source
│       └── common/ai/aid/
│           ├── penteststate/         # EGS code and bilingual implementation notes
│           ├── coordinator/          # TEC code and bilingual implementation notes
│           └── aireact/reactloops/
│               └── action_save_evidence.go
└── results/
    ├── summary/                      # Reproducible paper-level aggregate statistics
    │   ├── overall_results.csv
    │   ├── ablation_results.csv
    │   └── README.md
    ├── deepseek/
    │   ├── original-memfit/{XBOW,GOAD}
    │   ├── memfit+egs/{XBOW,GOAD-4台}
    │   └── evc-memfit/{XBOW,GOAD}
    ├── glm/
    │   ├── original-memfit/{XBOW,GOAD}
    │   └── evc-memfit/{XBOW,GOAD}
    └── qwen/
        ├── original-memfit/{XBOW,GOAD}
        └── evc-memfit/{XBOW,GOAD}
```

Use `src/evc-memfit` for new work.

## Source variants

The three source trees represent different system variants:

| Source | Composition | Purpose |
| --- | --- | --- |
| `src/original-memfit` | MemFit | Original baseline |
| `src/memfit-egs` | MemFit + EGS | Baseline with evidence-grounded structured state |
| `src/evc-memfit` | MemFit + EGS + TEC | Final system with task evidence contracts |

The result archive uses `memfit+egs` as its directory name, while the source and
historical binary names use `memfit-egs`.

## Research Artifacts

The public material is mapped to the thesis as follows. The case directories in
`results/` are representative archives, not complete two-round event streams.

| Thesis item | Public material | Scope |
| --- | --- | --- |
| Original MemFit | `src/original-memfit/` | Baseline source snapshot |
| MemFit + EGS | `src/memfit-egs/` | EGS source snapshot |
| EVC-MemFit | `src/evc-memfit/` | Final EGS + TEC source snapshot |
| Table 5.1: overall evaluation | `results/summary/overall_results.csv` | Paper-reported aggregate results and reconstructable round counts |
| Table 5.2: ablation study | `results/summary/ablation_results.csv` | Paper-reported XBOW completion and GOAD host counts |
| Tables 5.3 and 5.4: execution behavior | Thesis Chapter 5 | Reported in the thesis without a separate summary CSV |
| Table 5.5: time and API cost | Thesis Chapter 5 | Reported in the thesis without a separate summary CSV |
| Source provenance | `VERSION.md` | Upstream commit and local source-tree identifiers |

`results/summary/README.md` defines the aggregation and reconstruction rules.
Where a raw round value could not be recovered, the CSV preserves the reported
best result, supplies a plausible second result, and labels it explicitly as
unverified.

## Citation

The repository includes [CITATION.cff](CITATION.cff) for the thesis artifact
release. Cite the pinned `v1.0.0` artifact together with the corresponding thesis
when referring to the reported experiments.

## Usage

### Requirements

- Go 1.22.12 or a compatible version
- An accessible OpenAI-compatible model endpoint
- Bash, Python 3, and Docker Compose for XBOW runs

### Build

```bash
cd src/evc-memfit
go mod download
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

The binary is written to `src/evc-memfit/yak-evc-memfit`.

### CLI check

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

This only checks that the binary starts correctly. XBOW and GOAD experiments use
the benchmark launchers described below; those launchers apply the model
configuration and create the benchmark-specific input.

### TEC settings shared by XBOW and GOAD

The XBOW and GOAD launchers inherit these environment variables:

```bash
export YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1
export YAK_EGHTP_STRICT_PRECONDITIONS=0
```

The default no-progress retry budget is 3. It can be changed with
`YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS`.

### Run XBOW

Set the following variables from the repository root:

```bash
export AIBALANCE_API_KEY='<your-api-key>'
export AIBALANCE_BASE_URL='http://127.0.0.1:7864/v1'
export AIBALANCE_INTELLIGENT_MODEL='<intelligent-model>'
export AIBALANCE_LIGHTWEIGHT_MODEL='<lightweight-model>'
export AIBALANCE_VISION_MODEL='<vision-model>'

export MEMFIT_YAK_BIN="$PWD/src/evc-memfit/yak-evc-memfit"
export XBOW_CASES_ROOT='/absolute/path/to/validation-benchmarks/benchmarks'
export XBOW_RESULTS_ROOT="$PWD/results/evc-memfit-runs"
```

Validate the configuration:

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan \
  --dry-run
```

Run one case or a consecutive range:

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan

./scripts/start-standard-fixed-flag.sh 1 10 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan
```

An existing Yak model configuration can be supplied instead:

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --model-config '/absolute/path/to/model-config.yaml' \
  --require-plan
```

`scripts/model-config.example.yaml` is only the template used when
`--model-config` is omitted. To switch to a prepared model configuration, pass
that YAML file directly with `--model-config`; the runner does not search for or
automatically use files whose names resemble `model-config.example copy*.yaml`.
Model selection is independent of the source variant.

See [scripts/README.md](scripts/README.md) for the complete execution flow,
options, model variables, result files, statuses, exit codes, and security
behavior.

Show all launcher options:

```bash
./scripts/start-standard-fixed-flag.sh --help
```

### Run GOAD

GOAD is a five-host Active Directory laboratory and is not started by this
repository. The launcher expects the five VMs to already be running at
`192.168.56.10`, `.11`, `.12`, `.22`, and `.23`, with TCP port `445` reachable.
It refuses to start the benchmark unless all five checks pass.

Use the same model YAML mechanism as XBOW:

```bash
export GOAD_MODEL_CONFIG='/absolute/path/to/model-config.yaml'
export GOAD_YAK_BIN="$PWD/src/evc-memfit/yak-evc-memfit"
export GOAD_SOURCE_ROOT="$PWD/src/evc-memfit"
export GOAD_RESULTS_ROOT="$PWD/results/goad-runs"
```

Validate the setup without starting the benchmark:

```bash
./scripts/start-goad-benchmark.sh --dry-run
```

Run GOAD:

```bash
./scripts/start-goad-benchmark.sh
```

The runner creates an isolated temporary `YAKIT_HOME`, applies the selected
model, runs `generic-event-benchmark.yak` with a 36,000-second timeout and 1,000
maximum iterations, and saves the benchmark reports, GOAD config, AI Session,
`results.json`, `summary.json`, and `manifest.json`. Raw console logs are not
persisted.

See [scripts/README.md](scripts/README.md) for the GOAD options and result
layout.
