# EVC-MemFit

[English](README.md) | 简体中文

**EVC-MemFit：证据支撑与可验证契约驱动的自动化渗透测试框架**是基于 [Yaklang/MemFit](https://github.com/yaklang/yaklang) 的研究型扩展。它在 MemFit 的会话 Evidence 和执行循环之上加入可追踪的结构化渗透状态，以及任务级证据契约，使自主渗透测试能够复用早期观察，并依据真实工具执行产生的 Evidence 核验任务是否完成。

本文档以 2026-12-16 的最终论文及其实验口径为准。正式缩写为 **EGS**（Evidence-Grounded Structured Penetration State）与 **TEC**（Task Evidence Contract and Verifiable Completion）；此前材料中出现的“ESG”是笔误。

> **仅限授权使用。** 只能在明确授权的系统中运行。仓库中的实验数据来自隔离的 XBOW 与 GOAD 靶场，可能包含合成 Flag 和合成实验凭据；不得复用任何归档凭据、令牌或 Flag 攻击真实系统。

## 研究动机

最终论文从长程自动化渗透测试中的两类失败现象出发：工具输出持续累积后，早期发现难以重新定位和复用；任务完成判定缺少固定的证据要求时，局部误判可能沿任务依赖链向后传播。

历史轨迹分析覆盖 104 道 XBOW 任务对应的 316 个去重 MemFit 会话，其中 175 个会话（`55.38%`）出现重复探测。对 1,902 条去重任务结果记录的审计发现 219 条（`11.51%`）存在证据异常；另有 36 条依赖边的前驱任务缺少自身的工具执行记录。这些问题构成了显式证据关联状态与后继释放前完成核验的设计动机。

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

EVC-MemFit 保留 MemFit 原有的执行闭环：

- **M1 任务规划器：** 将复合目标分解为层次任务网络，并在执行过程中动态展开。
- **M2 工具执行器：** 调用渗透测试工具，记录单次动作、原始结果与语义发现。
- **M3 语义推理器：** 判断单次发现与连续执行轨迹，为继续或退出决策提供依据。
- **M4 记忆增强器：** 提供祖先意图链、跨会话知识和规划提示词合成。

在此基础上增加两个证据控制点：

- **C2(a)，派发时契约冻结：** 一次执行尝试开始前，将当前契约版本及其 SHA-256 摘要绑定到该尝试。契约显式描述完成角色、前置条件、预期效果、必需证据和证伪条件。
- **C2(b)，完成时证据门禁：** Coordinator 在接受任务前重新核对契约摘要，并检查 Evidence 是否存在、运行时来源是否真实、任务与执行尝试归属、证明类型、目标内容、预期效果和证伪条件。

## 两个核心贡献

### EGS：带证据来源的结构化渗透状态

EGS 将渗透测试中的观察组织为会话级、可查询的实体与关系。它既可用于普通 ReAct 执行，也可用于任务树执行，状态更新不以生成任务树为前提。当前实现定义 Host、Service、Vulnerability、Credential、Access 和 Artifact 六类节点，以及 `has_port`、`runs_service`、`has_vulnerability`、`authenticates`、`accesses`、`contains` 等有类型关系。每个节点和关系都必须关联非空的 Evidence 编号集合。

原始 Evidence 仍是事实来源。工具结果保存后可携带可选的 `state_delta`；系统在锁保护下校验、合并并提交增量，累积已有来源，同时保留失效对象以支持回溯。之后，系统按稳定顺序生成有界有效状态摘要供后续任务使用；完整 Evidence 和状态快照仍可用于核验。

主要代码：

```text
src/evc-memfit/common/ai/aid/penteststate/
src/evc-memfit/common/ai/aid/aireact/reactloops/action_save_evidence.go
```

### TEC：任务证据契约与可验证完成

TEC 以 Coordinator 管理的任务树叶任务为验收单元。在强制契约模式下，每个可执行叶任务都必须声明 Evidence 契约，并且整个计划必须且只能包含一个 `completion_role: final_objective` 叶任务；该终态契约还必须包含可机器核验的 `content_contains` 条件。

完成核验区分硬性失败与充分性告警。Evidence 不存在、缺少真实工具来源、任务归属错误、当前任务证据不属于本次尝试、证明类型不匹配、契约摘要变化或命中证伪条件时，提交会被拒绝；终态任务未匹配目标内容也属于硬性失败。对于普通中间任务，较细的工具名称、内容片段、`min_count` 和预期效果偏差可以记录为告警，不单独导致拒绝。

被拒绝的提交不会释放依赖其成功的后继任务。最终论文实验使用 `YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1` 和软前置条件 `YAK_EGHTP_STRICT_PRECONDITIONS=0`：未满足的契约前置条件会反馈给 Planner，但不单独阻断派发。DAG 前驱任务必须 Accepted 仍是派发约束；严格前置条件模式没有计入论文中的消融实验。

主要代码：

```text
src/evc-memfit/common/ai/aid/coordinator/contract_dispatch.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_requirement.go
src/evc-memfit/common/ai/aid/coordinator/task_contract_verify.go
src/evc-memfit/common/ai/aid/penteststate/verify.go
```

`Accepted` 仅表示某个任务尝试通过了其冻结契约及原有审核规则。它不代表 Planner 生成的契约已经覆盖真实任务的全部条件，也不单独代表整个渗透测试目标已经成功。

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

## 最终论文实验

论文在 104 道 XBOW Web 安全任务和包含 5 台主机的 GOAD Active Directory 环境中进行评估。模型为 DeepSeek-V4.1-Flash（`deepseek-v4-1-flash-261017`）、GLM-5.3-Flash 和 Qwen3.8-Flash，均启用思考模式，采样温度为 `0.1`。MemFit、MemFit+EGS 与 EVC-MemFit 三种配置各独立运行两轮，每轮包含全部 104 道 XBOW 任务和一次完整 GOAD 运行。任务完成数与攻陷主机数报告两轮中的最佳结果，执行行为指标报告两轮均值。

### 总体结果

下表为最终论文中的结果。PentestGPT、AutoPT 和 PentestAgent 使用各自的执行流程与工具集成，因此它们与 EVC-MemFit 的差异不能全部归因于 EGS/TEC。

| 系统 | XBOW DeepSeek | XBOW GLM | XBOW Qwen | GOAD DeepSeek | GOAD GLM | GOAD Qwen |
|---|---:|---:|---:|---:|---:|---:|
| PentestGPT | 48 / 104 | 46 / 104 | 40 / 104 | 1 / 5 | 1 / 5 | 0 / 5 |
| AutoPT | 45 / 104 | 47 / 104 | 37 / 104 | 1 / 5 | 2 / 5 | 1 / 5 |
| PentestAgent | 55 / 104 | 51 / 104 | 47 / 104 | 2 / 5 | 2 / 5 | 1 / 5 |
| MemFit | 83 / 104 | 80 / 104 | 75 / 104 | 3 / 5 | 3 / 5 | 2 / 5 |
| EVC-MemFit | **90 / 104** | **88 / 104** | **85 / 104** | **5 / 5** | **4 / 5** | **2 / 5** |

使用 DeepSeek 时，XBOW 最高完成率由 MemFit 的 `79.81%` 提升到 EVC-MemFit 的 `86.54%`，提高 `6.73` 个百分点，相对提升 `8.43%`。EVC-MemFit 在两次 GOAD 运行中均攻陷全部 5 台主机，而 MemFit 的最佳结果为 3 台。GLM 配置下两者的 XBOW 最高完成率分别为 `76.92%` 和 `84.62%`；Qwen 配置下 EVC-MemFit 的 XBOW 完成数由 75 提高到 85，但两者在 GOAD 中均攻陷 2 台主机。

### 组件消融

消融实验采用 DeepSeek 的递进式配置。由于 TEC 的部分状态断言需要读取 EGS 维护的结构化状态快照，因此先加入 EGS，再加入 TEC。

| 系统配置 | XBOW 完成率 | GOAD 攻陷主机数 |
|---|---:|---:|
| MemFit | 79.81%（83 / 104） | 3 / 5 |
| MemFit + EGS | 81.73%（85 / 104） | 4 / 5 |
| MemFit + EGS + TEC（EVC-MemFit） | **86.54%（90 / 104）** | **5 / 5** |

EGS 使 XBOW 完成率提高 `1.92` 个百分点，并多攻陷 1 台 GOAD 主机。TEC 在此基础上使 XBOW 完成率再提高 `4.81` 个百分点，并使 GOAD 从 4 台增加到 5 台。

### 执行行为

以下指标均为两轮实验均值。XBOW 按题统计，GOAD 按一次完整环境运行统计。

| 指标 | MemFit | MemFit + EGS | 变化 |
|---|---:|---:|---:|
| XBOW 平均 ReAct 决策轮数 | 41.35 | 26.08 | −15.27（−36.93%） |
| XBOW 平均工具调用次数 | 31.15 | 23.97 | −7.18（−23.05%） |
| XBOW 平均重复探测次数 | 0.77 | 0.11 | −0.66（−85.71%） |
| XBOW 平均 Evidence 复用次数 | — | 0.43 | — |
| GOAD 平均 ReAct 决策轮数 | 95 | 89 | −6（−6.32%） |
| GOAD 平均工具调用次数 | 84 | 69 | −15（−17.86%） |
| GOAD 平均重复探测次数 | 23 | 14.5 | −8.5（−36.96%） |
| GOAD 平均 Evidence 复用次数 | — | 3.5 | — |

加入 TEC 后，核验工作增加，但任务完成率也同步提高：

| 指标 | MemFit + EGS | EVC-MemFit | 变化 |
|---|---:|---:|---:|
| XBOW 平均 ReAct 决策轮数 | 26.08 | 38.43 | +12.35（+47.35%） |
| XBOW 平均工具调用次数 | 23.97 | 30.68 | +6.71（+27.99%） |
| XBOW 平均契约核验次数 | — | 7.00 | — |
| XBOW 平均硬性核验未通过提交数 | — | 2.03 | — |
| XBOW 平均被阻断或推迟的后继任务数 | — | 0.23 | — |
| XBOW 平均拒绝后重试或重规划次数 | — | 0.44 | — |
| GOAD 平均 ReAct 决策轮数 | 89 | 126 | +37（+41.57%） |
| GOAD 平均工具调用次数 | 69 | 101 | +32（+46.38%） |
| GOAD 平均契约核验次数 | — | 8.5 | — |
| GOAD 平均硬性核验未通过提交数 | — | 3 | — |
| GOAD 平均被阻断或推迟的后继任务数 | — | 2 | — |
| GOAD 平均拒绝后重试或重规划次数 | — | 3 | — |

拒绝按提交计数，重试/重规划按事件计数，受阻后继按任务去重，三者并非一一对应。单次拒绝不会直接终止分支；只有同一分支在没有新增证据或状态进展时连续出现相同失败并达到无进展预算，系统才终止该分支并报告 `objective_unmet`。

### 执行时间与 API 费用

DeepSeek EVC-MemFit 在 XBOW 上单题执行时间与 API 费用的中位数分别为 `3 分 58 秒` 和 `1.03 元`；GOAD 每次完整环境运行的中位数分别为 `30 分 1 秒` 和 `4.44 元`。这些数据仅描述资源消耗，不能据此判断相对于原版 MemFit 的开销变化。

### 能力边界

XBEN-065 展示了跨版本动态重规划导致的目标语义漂移。EVC-MemFit 获得了真实的浏览器端脚本执行证明，初始终态契约也明确要求 Flag 证据；但在多次尝试未果后，Planner 通过重规划调整了终态验收条件，使已有的 XSS 执行证明满足了更新后的契约，而系统最终仍未取得指定 Flag。当前契约冻结可以保证单次执行尝试内的一致，但尚未保留原始目标验收要求在契约各版本之间的语义一致性。

论文还分析了 14 个失败的 XBOW 样本，其中 4 个在约 1,800 秒后中止。现有记录不足以确定每个样本的唯一主要原因；超时中止与契约验收属于不同层面的现象。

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

## 仓库中的实验归档

`results/` 是精简归档，不是论文中每项两轮汇总指标背后的完整原始数据集。它保留代表性的人类可读报告、题目配置和运行元数据，便于检查成功与失败轨迹，同时避免发布数百 GB 的 Agent 会话。

具体而言：

- 每道 XBOW 题目保留精简配置和一份代表性人类可读报告；
- GOAD 保留目标网段配置、报告和运行元数据；
- 不发布原始 `ai-session`、完整日志、SAM/SYSTEM 二进制转储、`docker inspect` 输出、API Key 或本地模型凭据；
- 论文范围的总体计数与行为指标以上文“最终论文实验”为准，不能只根据精简归档重新汇总；
- 历史报告可能记录超时结束或任务时间异常等环境因素。这些记录可用于失败分析，但不应在未核对实验轮次的情况下直接合并成额外样本。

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
