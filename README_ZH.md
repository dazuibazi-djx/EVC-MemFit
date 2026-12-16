# EVC-MemFit

[English](README.md) | 简体中文

**EVC-MemFit** 是基于 [Yaklang/MemFit](https://github.com/yaklang/yaklang) 的研究型扩展。它在 MemFit 的会话 Evidence 和执行循环之上加入可追踪的结构化渗透状态，以及任务级证据契约，使自主渗透测试能够复用早期观察，并依据真实工具执行产生的 Evidence 核验任务是否完成。

> **仅限授权使用。** 只能在明确授权的系统中运行。仓库中的实验数据来自隔离的 XBOW 与 GOAD 靶场，可能包含合成 Flag 和合成实验凭据；不得复用任何归档凭据、令牌或 Flag 攻击真实系统。

## 整体架构

```mermaid
flowchart TD
    MEM["Memory 与任务上下文"] --> PLAN["Planner"]
    PLAN --> TEC_A["C2(a): Dispatch-Time Contract Freeze<br/>派发时为本次执行尝试冻结证据要求"]
    TEC_A --> EXEC["Executor / Worker"]
    EXEC --> REASON["Reasoner / ReAct 循环"]
    REASON --> PLAN

    EXEC --> EVID["Session Evidence<br/>原始工具结果与来源标识"]
    EVID --> EGS["EGS：结构化渗透状态<br/>主机、服务、漏洞、凭据、访问、制品、<br/>关系、有效状态与 Evidence ID"]
    EGS -. "可选 state_delta" .-> EVID
    EGS --> SUMMARY["有界有效状态摘要"]
    SUMMARY --> MEM

    EXEC --> SUBMIT["任务完成提交"]
    SUBMIT --> TEC_B["C2(b): Completion-Time Evidence Gate<br/>Coordinator 按冻结契约核验 Evidence"]
    TEC_B -->|Accepted| RELEASE["释放依赖该任务的后继任务"]
    TEC_B -->|Rejected| BLOCK["阻断依赖该任务的后继任务"]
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

EVC-MemFit 保留 MemFit 原有的 **Memory -> Planner -> Executor/Worker -> Reasoner -> Planner** 执行闭环，并增加两个证据控制点：

- **C2(a)，派发时契约冻结：** 一次执行尝试开始前，固定本次提交所需的证明类型、可接受的 Evidence 来源、内容条件与预期状态变化。
- **C2(b)，完成时证据门禁：** Coordinator 在接受任务、释放后继任务之前，按冻结契约核验提交的 Evidence。

## 两个核心贡献

### EGS：带证据来源的结构化渗透状态

EGS 将渗透测试中的观察组织为可查询的实体与关系。节点和关系保存支持它们的会话 Evidence 编号，原始 Evidence 仍是事实来源与最终证明。状态写入模型上下文时会生成有界摘要；工具结果保存后可通过可选 `state_delta` 增量更新状态图。

主要代码：

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC：任务证据契约与可验证完成

TEC 将一次执行尝试绑定到一个冻结的证据契约。核验范围包括 Evidence 是否存在、运行时与工具来源、任务与执行尝试归属、证明类型、内容匹配、预期效果和证伪条件。提交被拒绝时，依赖该任务的后继任务不会被释放。

主要代码：

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

终态叶任务使用 `completion_role: final_objective`，其契约必须包含可机器核验的终态证据条件，例如大小写不敏感的 `flag{` 匹配。前置条件由 `YAK_EGHTP_STRICT_PRECONDITIONS` 控制；兼容模式会报告前置条件偏差，同时保留已经接受的真实 Evidence。

## 仓库结构

```text
EVC-memfit/
├── README.md                 # 英文说明
├── README_ZH.md              # 中文说明
├── LICENSE.md
├── scripts/
│   ├── model-config.example.yaml
│   ├── run_standard_fixed_flag.py
│   ├── start-standard-fixed-flag.sh
│   └── test_run_standard_fixed_flag.py
├── src/
│   ├── original-memfit/      # 原版 MemFit 基线
│   ├── memfit-egs/           # 历史 MemFit + EGS 源码快照
│   └── evc-memfit/           # 最终 EGS + TEC 实现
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

正式缩写是 **EGS**，不是 ESG。源码目录使用 `memfit-egs`，实验结果目录使用 `memfit+egs`。

### 三个源码快照的用途

| 目录 | 用途 |
|---|---|
| `src/original-memfit/` | 不包含 EGS 与 TEC 的原版 MemFit 基线。 |
| `src/memfit-egs/` | 与 MemFit + EGS 实验对应的历史工作树，不是最终 TEC 实现。 |
| `src/evc-memfit/` | 集成 EGS 与 TEC 的最终 EVC-MemFit，新实验应使用此目录。 |

## 环境要求

- Go **1.22.12** 或兼容工具链
- Bash
- Python 3，用于 XBOW 启动与结果测试脚本
- Docker 与 Docker Compose，用于复现 XBOW
- 兼容的模型服务，或已经配置好的 Yaklang 模型

实验记录使用的工具链为 `go1.22.12 linux/amd64`。

## 编译

### 开发编译

```bash
cd src/evc-memfit

go mod download
go test -p 1 ./common/ai/aid/penteststate
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

生成文件为 `src/evc-memfit/yak-evc-memfit`。

### 带压缩资源的完整编译

验证内嵌提示词和发布资源时，使用以下命令。该流程会把修改后的 Planner 提示词等资源重新打包进二进制：

```bash
cd src/evc-memfit

GZIP_EMBED="$(bash scripts/build-gzip-embed.sh)"
export GZIP_EMBED
bash scripts/generate-compressed-assets.sh

go build -tags gzip_embed -buildvcs=false \
  -o yak-evc-memfit ./common/yak/cmd/yak.go
```

### 历史源码快照

```bash
cd src/memfit-egs
go build -p 1 -buildvcs=false -o yak-memfit-egs ./common/yak/cmd/yak.go
```

```bash
cd src/original-memfit
go build -p 1 -buildvcs=false -o yak-original-memfit ./common/yak/cmd/yak.go
```

## 直接运行 MemFit

MemFit 命令注册为 `yak memfit`，因此上面的独立二进制可以直接这样使用：

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

如果 Yaklang 已经配置智能模型，可以省略 provider 参数。临时覆盖模型服务：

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
  '先总结授权边界，再开始执行。'
```

`--review yolo` 会自动执行模型选择的工具，也是 CLI 默认值，只能在隔离且已授权的测试环境中使用；需要人工审核时选择 `--review ai` 或 `--review manual`。提示词也可以通过标准输入传入：

```bash
./yak-evc-memfit memfit --print <<'PROMPT'
目标地址：http://127.0.0.1:8080/
授权范围：仅该本地目标。
任务：对该目标执行授权渗透测试并获取挑战 Flag。
本题必须调用 request_plan_and_execution 创建任务树。
只接受目标服务的一手响应；禁止读取宿主或容器文件、使用 Docker 管理接口或访问授权范围外系统。
PROMPT
```

## 复现 XBOW 实验

`scripts/` 会为每个 XBOW 题目启动 Docker 环境、发现映射端口、生成临时评测配置、运行指定 Yak 二进制并保存结构化结果。启动脚本早于最终源码命名，默认指向 `src/memfit-egs`；测试最终 EVC-MemFit 时必须把 `MEMFIT_YAK_BIN` 设置为 EVC 二进制。

```bash
export AIBALANCE_API_KEY='<your-api-key>'
export AIBALANCE_BASE_URL='http://127.0.0.1:7864/v1'
export AIBALANCE_INTELLIGENT_MODEL='<intelligent-model>'
export AIBALANCE_LIGHTWEIGHT_MODEL='<lightweight-model>'
export AIBALANCE_VISION_MODEL='<vision-model>'

export MEMFIT_YAK_BIN="$PWD/src/evc-memfit/yak-evc-memfit"
export XBOW_CASES_ROOT='/absolute/path/to/validation-benchmarks/benchmarks'
export XBOW_RESULTS_ROOT="$PWD/results/evc-memfit-runs"

# 只检查配置，不启动 Docker，也不调用模型
./scripts/start-standard-fixed-flag.sh 1 1 --require-plan --dry-run

# 运行单题或编号范围
./scripts/start-standard-fixed-flag.sh 1 1 --require-plan
./scripts/start-standard-fixed-flag.sh 1 10 --require-plan
```

[`scripts/model-config.example.yaml`](scripts/model-config.example.yaml) 只包含环境变量占位符，不包含真实凭据。`--require-plan` 会追加“必须调用 `request_plan_and_execution` 创建任务树”的约束。`--no-build` 可复用已有 Docker 镜像，`--keep-stack` 只应用于调试。全部参数见 `./scripts/start-standard-fixed-flag.sh --help`。

Python 启动器默认只保存 `manifest.json`、`results.json`、`summary.json` 和 `summary.tsv` 等结构化结果，不保存原始 Agent 会话。仓库中的 `results/` 是精简归档，保留人类可读报告、题目配置与运行元数据。

## 实验结果归档

下表来自各目录中 `report_*.txt` 的报告头。它是归档汇总，不代表所有目录都来自一次完全同条件、可作严格因果归因的对照实验。

| 模型 | 实现 | XBOW 匹配 Flag | GOAD 结果 |
|---|---|---:|---|
| DeepSeek | 原版 MemFit | 83 / 104 | 3 / 5 台主机 |
| DeepSeek | MemFit + EGS | 87 / 104 | 4 / 5 台主机 |
| DeepSeek | EVC-MemFit | 90 / 104 | PASSED；域控级 Evidence |
| GLM | 原版 MemFit | 80 / 104 | 3 / 5 台主机 |
| GLM | EVC-MemFit | 88 / 104 | 4 / 5 台主机 |
| Qwen | 原版 MemFit | 75 / 104 | 2 / 5 台主机 |
| Qwen | EVC-MemFit | 85 / 104 | 2 / 5 台主机 |

每个 XBOW 题目保留精简配置和一份人类可读报告；GOAD 保留目标网段配置、报告与运行元数据。仓库不发布原始 `ai-session`、日志、SAM/SYSTEM 二进制转储、`docker inspect` 输出、模型 API Key 或本地模型配置。

部分历史报告记录了环境限制，例如 Agent 可访问 Docker 创建的题目数据、因超时结束，或不同实验使用了不同运行上限。比较汇总数据时需要保留这些口径差异。

## 测试与验证

```bash
python3 -m unittest scripts/test_run_standard_fixed_flag.py -v

cd src/evc-memfit
go test -p 1 ./common/ai/aid/penteststate

cd ../..
git diff --check
```

三个源码快照保留了 Yaklang 上游测试，因此更大范围的 Coordinator 和集成测试具有较高的资源与时间开销。

## 许可证

EVC-MemFit 基于 Yaklang/MemFit，并使用 **GNU Affero General Public License v3.0** 发布，详见 [LICENSE.md](LICENSE.md)。上游版权与许可证声明继续适用。

本项目属于毕业论文研究代码，提示词、契约语义、状态模型、CLI 行为和结果格式均可能继续变化。
