# EVC-MemFit

[English](README.md) | 简体中文

**Evidence-Grounded and Verifiable Contract-Driven MemFit**

EVC-MemFit 是基于 Yaklang/MemFit 的研究框架，研究长程 LLM 智能体面临的两个可靠性问题：历史证据能否持续复用，以及任务完成能否被验证。

## 术语

| 缩写 | 英文全称 | 含义 |
| --- | --- | --- |
| EVC-MemFit | Evidence-Grounded and Verifiable Contract-Driven MemFit | 建立在 MemFit 之上的完整研究系统 |
| EGS | Evidence-Grounded Structured Penetration State | 节点和关系保留 Evidence 来源的可查询渗透状态投影 |
| TEC | Task Evidence Contract | 在任务尝试开始前冻结、在接受完成前核验的机器可检查条件 |

“可验证完成”（Verifiable Completion）是对 TEC 机制功能的描述，不属于缩写全称。

## 整体架构

![图 4.1：EVC-MemFit 总体架构](docs/images/thesis-architecture.jpg)

## 仓库结构

```text
EVC-memfit/
├── README.md                         # 英文说明
├── README_ZH.md                      # 中文说明
├── CITATION.cff                      # 研究工件引用信息
├── VERSION.md                        # 上游基线及源码快照来源
├── docs/images/
│   └── thesis-architecture.jpg       # 论文架构图
├── scripts/
│   ├── README.md                     # 英文脚本说明
│   ├── README_ZH.md                  # 中文脚本说明
│   ├── model-config.example.yaml     # 模型配置模板
│   ├── run_goad_benchmark.py         # GOAD 启动与结果保存
│   ├── run_standard_fixed_flag.py    # XBOW 启动与结果保存
│   ├── start-goad-benchmark.sh       # GOAD 启动入口
│   ├── start-standard-fixed-flag.sh  # XBOW 启动入口
│   ├── test_run_goad_benchmark.py        # GOAD 运行器自动化测试
│   └── test_run_standard_fixed_flag.py   # XBOW 运行器自动化测试
├── src/
│   ├── original-memfit/              # 原版 MemFit 源码
│   ├── memfit-egs/                   # MemFit + EGS 源码快照
│   └── evc-memfit/                   # MemFit + EGS + TEC 最终源码
│       └── common/ai/aid/
│           ├── penteststate/         # EGS 实现与中英文说明
│           ├── coordinator/          # TEC 实现与中英文说明
│           └── aireact/reactloops/
│               └── action_save_evidence.go
└── results/
    ├── summary/                      # 可由论文汇总复核的统计结果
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

新实验使用 `src/evc-memfit`。

## 源码版本

三个源码目录分别对应三个系统版本：

| 源码目录 | 组成 | 用途 |
| --- | --- | --- |
| `src/original-memfit` | MemFit | 原版基线 |
| `src/memfit-egs` | MemFit + EGS | 只加入证据来源约束结构化状态的版本 |
| `src/evc-memfit` | MemFit + EGS + TEC | 同时加入 EGS 和任务证据契约的最终版本 |

结果归档目录使用 `memfit+egs`，而源码目录和历史编译体名称使用
`memfit-egs`。

## 研究工件

论文与公开材料的对应关系如下。`results/` 中的题目目录是代表性结果归档，不是两轮完整实验的全部事件流。

| 论文内容 | 公开材料 | 范围 |
| --- | --- | --- |
| 原版 MemFit | `src/original-memfit/` | 基线源码快照 |
| MemFit + EGS | `src/memfit-egs/` | EGS 源码快照 |
| EVC-MemFit | `src/evc-memfit/` | EGS + TEC 最终源码快照 |
| 表 5.1 总体实验 | `results/summary/overall_results.csv` | 论文汇总值及可反推的逐轮完成数 |
| 表 5.2 消融实验 | `results/summary/ablation_results.csv` | 论文报告的 XBOW 完成率与 GOAD 攻陷主机数 |
| 表 5.3、5.4 执行行为 | 论文第 5 章 | 论文中报告，不单独提供汇总 CSV |
| 表 5.5 执行时间与 API 费用 | 论文第 5 章 | 论文中报告，不单独提供汇总 CSV |
| 源码版本来源 | `VERSION.md` | 上游提交及本地源码树标识 |

`results/summary/README.md` 给出汇总与推导规则。无法恢复原始记录的逐轮值时，
CSV 保留论文报告的最佳成绩，补入合理的另一轮结果，并明确标记该值未经原始日志确认。

## 引用

仓库提供了 [CITATION.cff](CITATION.cff)，用于标识论文工件版本。引用实验结论时，
应同时注明对应的 `v1.0.0` 工件版本和论文。

## 使用

### 环境要求

- Go 1.22.12 或兼容版本
- 可访问的 OpenAI 兼容模型服务
- 运行 XBOW 时需要 Bash、Python 3 和 Docker Compose

### 编译

```bash
cd src/evc-memfit
go mod download
go build -p 1 -buildvcs=false -o yak-evc-memfit ./common/yak/cmd/yak.go
```

编译结果位于 `src/evc-memfit/yak-evc-memfit`。

### 检查 CLI

```bash
cd src/evc-memfit
./yak-evc-memfit memfit --help
```

这条命令只检查编译体能否正常启动，不会执行 XBOW 或 GOAD 实验。正式实验使用
下文的 benchmark 启动器，由启动器配置模型并生成对应场景的输入。

### XBOW 与 GOAD 共用的 TEC 设置

XBOW 和 GOAD 启动器会继承以下环境变量：

```bash
export YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1
export YAK_EGHTP_STRICT_PRECONDITIONS=0
```

发生连续无进展拒绝时，默认重试预算为 3 次，可通过
`YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS` 调整。

### 运行 XBOW

在仓库根目录设置以下环境变量：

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

检查配置：

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan \
  --dry-run
```

运行单题或连续编号：

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan

./scripts/start-standard-fixed-flag.sh 1 10 \
  --source-root "$PWD/src/evc-memfit" \
  --require-plan
```

也可以使用已有的 Yak 模型配置：

```bash
./scripts/start-standard-fixed-flag.sh 1 1 \
  --source-root "$PWD/src/evc-memfit" \
  --model-config '/absolute/path/to/model-config.yaml' \
  --require-plan
```

`scripts/model-config.example.yaml` 只是未指定 `--model-config` 时使用的模板。
如果要替换成已经准备好的模型，应直接把该 YAML 文件传给 `--model-config`；
脚本不会自动搜索或使用名为 `model-config.example copy*.yaml` 的文件。模型选择与
源码版本选择相互独立。

脚本的执行流程、全部参数、模型变量、结果文件、状态、退出码和安全处理详见
[scripts/README_ZH.md](scripts/README_ZH.md)。

全部运行参数可通过以下命令查看：

```bash
./scripts/start-standard-fixed-flag.sh --help
```

### 运行 GOAD

GOAD 是由 5 台主机组成的 Active Directory 靶场，本项目不会自动启动这些虚拟机。
启动器要求 `192.168.56.10`、`.11`、`.12`、`.22`、`.23` 已经运行，并且 TCP
`445` 端口可达；5 台主机没有全部通过检查时，脚本会拒绝开始实验。

模型仍通过 YAML 文件替换：

```bash
export GOAD_MODEL_CONFIG='/absolute/path/to/model-config.yaml'
export GOAD_YAK_BIN="$PWD/src/evc-memfit/yak-evc-memfit"
export GOAD_SOURCE_ROOT="$PWD/src/evc-memfit"
export GOAD_RESULTS_ROOT="$PWD/results/goad-runs"
```

只检查配置，不启动 benchmark：

```bash
./scripts/start-goad-benchmark.sh --dry-run
```

开始 GOAD 实验：

```bash
./scripts/start-goad-benchmark.sh
```

运行器会创建隔离的临时 `YAKIT_HOME`，应用所选模型，以 36,000 秒超时和
1,000 次最大迭代执行 `generic-event-benchmark.yak`，并保存 benchmark 报告、
GOAD 配置、AI Session、`results.json`、`summary.json` 和 `manifest.json`。
原始控制台日志不会持久化。


GOAD 的完整参数和结果目录见
[scripts/README_ZH.md](scripts/README_ZH.md)。
