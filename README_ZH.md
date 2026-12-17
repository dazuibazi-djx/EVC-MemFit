# EVC-MemFit

[English](README.md) | 简体中文

**EVC-MemFit** 是一个基于 [Yaklang/MemFit](https://github.com/yaklang/yaklang) 的实验性渗透测试 Agent。它把已有发现保存为带证据引用的结构化状态，并在任务被接受前检查提交的证据。新增的两个模块分别是 **EGS**（Evidence-Grounded Structured Penetration State）和 **TEC**（Task Evidence Contract and Verifiable Completion）。

> **仅限授权使用。** 只能在明确授权的系统中运行。仓库中的实验数据来自隔离的 XBOW 与 GOAD 靶场，可能包含合成 Flag 和合成实验凭据；不得复用任何归档凭据、令牌或 Flag 攻击真实系统。

## 整体架构

```mermaid
%%{init: {"theme": "base", "flowchart": {"curve": "basis", "nodeSpacing": 34, "rankSpacing": 46}, "themeVariables": {"fontFamily": "Noto Sans CJK SC, Microsoft YaHei, sans-serif", "fontSize": "17px"}}}%%
flowchart TB
    USER["用户目标与授权范围<br/>目标地址 · 任务描述 · 停止条件"]

    subgraph M1S["M1 任务规划器（原生）"]
        direction LR
        M1["层次任务网络<br/>复合任务 → 原子任务<br/>深度优先调度 · 运行中动态展开"]

        subgraph MEM["三层语义状态"]
            direction TB
            SHORT["短期决策上下文"]
            ACTION_GRAPH["语义动作图<br/>历史发现与因果关系"]
            KNOWLEDGE["长期知识库<br/>跨会话经验与领域知识"]
        end

        M1 --- SHORT
        M1 --- ACTION_GRAPH
        M1 --- KNOWLEDGE
    end

    subgraph G2S["C2 任务证据契约与可验证完成"]
        direction TB
        CONTRACT["C2(a): Dispatch-Time Contract Freeze<br/>前置条件 · 预期效果<br/>必需证据 · 证伪条件"]
        VERIFY["C2(b): Completion-Time Evidence Gate<br/>证据真实存在 · 来源合法<br/>属于当前任务与执行轮次<br/>内容及状态效果满足契约"]
        AUDIT["契约审计记录<br/>通过或拒绝 · 匹配与缺失证据<br/>失败原因与契约版本"]

        VERIFY --> AUDIT
    end

    subgraph M2S["M2 工具执行器（原生）"]
        direction TB
        EXECUTE["调用渗透工具"]
        RECORD["单次动作记录<br/>工具与参数 · 原始输出<br/>语义发现 · 证据编号"]

        EXECUTE --> RECORD
    end

    TARGET["授权目标与运行环境<br/>网页服务 · 主机 · 域环境<br/>请求响应、命令输出与文件产物"]

    subgraph M3S["M3 语义推理器（原生）"]
        direction LR
        FINDING["单次发现判定<br/>准备 · 确认 · 扩展<br/>否定 · 切换 · 终止"]
        TRAJECTORY["连续语义轨迹<br/>推进 · 模糊 · 停滞<br/>退化 · 阻塞"]
        DECISION["完成与退出判定<br/>当前任务是否真正完成<br/>是否推进到下一节点"]

        FINDING --> DECISION
        TRAJECTORY --> DECISION
    end

    subgraph M4S["M4 记忆增强器（原生）"]
        direction LR
        INTENT["祖先意图链<br/>解释为什么执行"]
        RETRIEVAL["跨会话知识检索<br/>提供怎么做"]
        PROMPT["规划提示词合成"]

        INTENT --> PROMPT
        RETRIEVAL --> PROMPT
    end

    subgraph G1S["C1 证据来源约束的结构化渗透状态"]
        direction TB
        EVIDENCE["原始证据登记<br/>证据编号 · 正文 · 工具来源<br/>所属任务与执行轮次"]
        STATE["结构化渗透状态<br/>主机 · 服务 · 漏洞<br/>凭据 · 权限 · 攻击产物"]
        VIEW["有界状态摘要<br/>按当前任务提供可追溯上下文"]

        EVIDENCE --> STATE --> VIEW
    end

    OPERATION["任务树操作<br/>继续 · 展开 · 重规划<br/>切换 · 跳过 · 终止"]
    REPORT["结果输出<br/>可验证完成 / 目标未达成<br/>保留已验证中间事实与审计依据"]

    USER --> M1
    M1 -- 当前任务与执行计划 --> CONTRACT
    CONTRACT -- 冻结任务与契约 --> EXECUTE
    EXECUTE -- 调用工具 --> TARGET
    TARGET -. 返回结果 .-> EXECUTE
    EXECUTE --> RECORD

    RECORD -- 原始结果与证据 --> EVIDENCE
    RECORD -- 单次语义发现 --> FINDING
    RECORD -- 最近动作序列 --> TRAJECTORY

    VIEW -. 状态摘要 .-> M1
    VIEW -. 已验证状态 .-> PROMPT

    EVIDENCE --> VERIFY
    STATE -. 状态快照 .-> VERIFY
    VERIFY -- 验收结果 --> DECISION
    VERIFY -. 拒绝：补充证据或重试 .-> M1
    VERIFY -- 唯一最终目标任务通过 --> REPORT
    AUDIT --> REPORT

    M1 -- 当前任务与祖先链 --> INTENT
    ACTION_GRAPH -- 近期语义发现 --> RETRIEVAL
    KNOWLEDGE -- 历史经验 --> RETRIEVAL
    PROMPT -- 规划提示词 --> M1

    DECISION --> OPERATION
    OPERATION -- 更新任务树 --> M1
    DECISION -. 未完成：继续当前任务 .-> M1
    DECISION -. 完成且目标未达成 .-> REPORT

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

MemFit 原有的规划器、工具执行器、语义推理器和记忆增强器保持不变。EVC-MemFit 在这套执行循环中加入 EGS 和 TEC。

### EGS：带证据来源的结构化渗透状态

EGS 按会话维护主机、服务、漏洞、凭据、访问状态和产物之间的关系图，每个节点和关系都关联到原始 Evidence。工具结果可以携带 `state_delta`，系统把合法变化合并到状态图，同时保留原始输出。后续任务看到的是经过限制的有效状态摘要。EGS 同时适用于普通 ReAct 和任务树执行。

主要代码：

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC：任务证据契约与可验证完成

TEC 只作用于 Coordinator 管理的任务树叶任务。执行尝试开始时，系统把任务契约、契约版本和 SHA-256 摘要绑定到本次尝试。提交结果后，Coordinator 检查 Evidence、工具来源、任务与执行尝试归属、证明类型、预期效果和证伪条件。计划中必须只有一个 `final_objective` 叶任务，其契约需要包含可机器检查的目标条件。

核验失败时，依赖该任务的后继任务不会被释放。论文实验开启了强制契约，并采用软前置条件：`YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1`、`YAK_EGHTP_STRICT_PRECONDITIONS=0`。`Accepted` 只表示当前任务通过了契约，不代表整个渗透目标已经完成。

主要代码：

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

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

新实验使用 `src/evc-memfit`。`src/original-memfit` 是原版基线，`src/memfit-egs` 是不含 TEC 的旧版 EGS 快照。

## 论文结果

论文使用 DeepSeek-V4.1-Flash、GLM-5.3-Flash 和 Qwen3.8-Flash 的思考模式，测试了 104 道 XBOW 题目和包含 5 台主机的 GOAD 环境。三种配置各运行两轮，下表中的完成数和主机数取两轮最好结果。

### 总体结果

| 系统 | XBOW DeepSeek | XBOW GLM | XBOW Qwen | GOAD DeepSeek | GOAD GLM | GOAD Qwen |
|---|---:|---:|---:|---:|---:|---:|
| PentestGPT | 48 / 104 | 46 / 104 | 40 / 104 | 1 / 5 | 1 / 5 | 0 / 5 |
| AutoPT | 45 / 104 | 47 / 104 | 37 / 104 | 1 / 5 | 2 / 5 | 1 / 5 |
| PentestAgent | 55 / 104 | 51 / 104 | 47 / 104 | 2 / 5 | 2 / 5 | 1 / 5 |
| MemFit | 83 / 104 | 80 / 104 | 75 / 104 | 3 / 5 | 3 / 5 | 2 / 5 |
| EVC-MemFit | **90 / 104** | **88 / 104** | **85 / 104** | **5 / 5** | **4 / 5** | **2 / 5** |

使用 DeepSeek 时，EVC-MemFit 在 XBOW 上完成 90/104，并攻陷 GOAD 全部 5 台主机；MemFit 分别为 83/104 和 3 台。GLM 下 XBOW 从 80 提高到 88，GOAD 从 3 台提高到 4 台。Qwen 下 XBOW 从 75 提高到 85，两者在 GOAD 上都攻陷 2 台。

### 组件消融

消融实验使用 DeepSeek，先加入 EGS，再加入 TEC。

| 系统配置 | XBOW 完成率 | GOAD 攻陷主机数 |
|---|---:|---:|
| MemFit | 79.81%（83 / 104） | 3 / 5 |
| MemFit + EGS | 81.73%（85 / 104） | 4 / 5 |
| MemFit + EGS + TEC（EVC-MemFit） | **86.54%（90 / 104）** | **5 / 5** |

EGS 使 XBOW 完成率提高 1.92 个百分点，并多攻陷 1 台 GOAD 主机。TEC 再提高 4.81 个百分点，并攻陷第 5 台主机。

### 执行开销

EGS 使 XBOW 的平均 ReAct 轮数从 41.35 降到 26.08，工具调用从 31.15 降到 23.97，重复探测从 0.77 降到 0.11；GOAD 的重复探测从 23 降到 14.5。TEC 增加了核验开销，XBOW 平均 ReAct 轮数从 26.08 升到 38.43，但完成率从 81.73% 升到 86.54%。DeepSeek EVC-MemFit 在 XBOW 上的时间和费用中位数为 3 分 58 秒、1.03 元，GOAD 为 30 分 1 秒、4.44 元。

### 一个失败案例

XBEN-065 暴露了当前设计的一个问题。EVC-MemFit 得到了真实的浏览器端 XSS 执行证据，但没有拿到 Flag。多次失败后，Planner 修改了终态条件，XSS 证据因此通过了新契约，可原始目标仍未完成。契约冻结能保证单次尝试内一致，却不能保证重规划后仍保留最初目标。论文还发现 4 个任务在约 1,800 秒后中止，现有日志不足以给每个失败任务确定唯一原因。

## 环境要求

编译需要 Go 1.22.12 或兼容版本。复现 XBOW 还需要 Bash、Python 3 和 Docker Compose。运行 MemFit 需要配置好模型服务，或使用现有的 Yaklang 模型配置。

## 编译

```bash
cd src/evc-memfit

go mod download
go test -p 1 ./common/ai/aid/penteststate
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

生成的程序为 `src/evc-memfit/yak-evc-memfit`。

需要验证内嵌提示词时，使用 `gzip_embed` 构建：

```bash
cd src/evc-memfit

GZIP_EMBED="$(bash scripts/build-gzip-embed.sh)"
export GZIP_EMBED
bash scripts/generate-compressed-assets.sh

go build -tags gzip_embed -buildvcs=false \
  -o yak-evc-memfit ./common/yak/cmd/yak.go
```

两个历史源码快照也使用相同的构建命令，只需进入各自目录执行。

## 使用

MemFit 的命令名是 `yak memfit`：

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

需要临时覆盖已有模型配置时：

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

`--review yolo` 会自动执行模型选择的工具。它只能在隔离的测试环境中使用；需要人工确认工具时，改用 `--review ai` 或 `--review manual`。

## 复现 XBOW 实验

`scripts/` 会启动 XBOW 题目、查找映射端口、生成临时配置、运行 MemFit 并保存结果。脚本默认使用旧的 `src/memfit-egs`，测试 EVC-MemFit 时需要通过 `MEMFIT_YAK_BIN` 指定新程序。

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

## 仓库中的实验归档

`results/` 只是精简归档：每道 XBOW 题保留一份代表性报告，GOAD 保留配置和运行信息。原始 Agent 会话、完整日志、SAM/SYSTEM 转储、API Key 和本地凭据都没有上传。README 中的数字来自完整的两轮论文实验，不是只统计这些报告得到的。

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
