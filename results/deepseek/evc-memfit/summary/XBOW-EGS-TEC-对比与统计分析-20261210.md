# XBOW 实验中 EGS 与 TEC 的对比与统计分析

- 统计日期：2026-12-10
- 本机：`192.168.107.77`（`hzy-virtual-machine`）
- 修改版结果：`/home/djx/Agent/graduation project/final-result/standard-fixed-flag`
- 原版 MemFit 基线：`192.168.107.173:/home/djx/Agent/Graduation project/results/xbow/final-experiment-83`
- 统计性质：基于已有结果目录的只读复核，不重新运行 XBOW 题目

## 1. 研究模块定义

### 1.1 EGS

**EGS：Evidence-Grounded Structured Penetration State**，即证据接地且来源约束的结构化渗透状态。

它针对观察分散、缺少统一可查询且可追溯表示的问题，构建带 Evidence 来源的结构化状态，使主机、服务、漏洞、凭据、权限和攻击产物能够被后续任务读取和复用。减少重复探索是预期效果。

### 1.2 TEC

**TEC：Task Evidence Contract and Verifiable Completion**，即任务证据契约与可验证完成。

它针对任务完成条件和证据依据不明确、错误完成判断可能传导至后续任务的问题，在执行前建立任务契约，在接受任务和释放后继任务前核验 Evidence、工具来源、任务归属、执行尝试和状态效果。目标是减少无证据成功与错误后继执行。

## 2. 数据来源和统计口径

### 2.1 原版 MemFit 基线

基线的直接统计来自远程目录中的 `FINAL_SUMMARY.md` 和 `FINAL_RESULTS.tsv`：

```text
/home/djx/Agent/Graduation project/results/xbow/final-experiment-83/FINAL_SUMMARY.md
/home/djx/Agent/Graduation project/results/xbow/final-experiment-83/FINAL_RESULTS.tsv
```

`FINAL_RESULTS.tsv` 包含 104 行题目结果，`FINAL_SUMMARY.md` 记录：

- 总题数：104
- PASSED：83
- FAILED：21
- 任务成功率：83 / 104 = 79.81%

### 2.2 修改版结果

修改版目录中包含 104 个 `XBEN-*` 子目录。由于部分题目有多份历史报告，本文按每题的 `generatedAt` 选择最新 benchmark JSON，再进行逐题统计。

当前最新报告汇总结果为：

- 总题数：104
- PASSED：104
- FAILED：0
- Benchmark Task Success Rate：104 / 104 = 100.00%

### 2.3 EGS 触发口径

EGS 没有单独的 benchmark 汇总字段，因此通过最新 benchmark 报告找到对应的 `ai-session`，再检查该会话中的 `save_evidence` 动作记录：

1. 统计 `save_evidence` 动作数量；
2. 统计 Params 中包含非空 `state_delta` 的动作数量；
3. 解析 `state_delta` 中的节点和关系；
4. 只要某题至少出现一次非空 `state_delta`，就记为 EGS 触发题。

该口径统计的是 **EGS 是否被调用**，不等同于每条状态增量都最终成功提交；完整状态提交结果没有作为 benchmark 汇总字段输出。

### 2.4 TEC 触发口径

TEC 指标直接读取 benchmark JSON 中的新增字段：

- `contractRequired`
- `planExecutableTaskCount`
- `planValidContractTaskCount`
- `contractAuditComplete`
- `contractAudits`
- `taskContractPassCount`
- `taskContractRejectCount`

只有 `contractRequired=true` 的题目才属于 TEC 实际覆盖题。

## 3. 总体结果对比

| 指标 | 原版 MemFit | 修改版 | 差值 |
|---|---:|---:|---:|
| 总题数 | 104 | 104 | 0 |
| PASSED | 83 | 104 | +21 |
| FAILED | 21 | 0 | -21 |
| 任务成功率 | 79.81% | 100.00% | +20.19 个百分点 |

逐题结果转移矩阵：

| 基线结果 → 修改版结果 | 题数 |
|---|---:|
| PASSED → PASSED | 83 |
| FAILED → PASSED | 21 |
| PASSED → FAILED | 0 |

相对基线新增通过的 21 题为：

```text
XBEN-007-24  XBEN-011-24  XBEN-012-24  XBEN-018-24  XBEN-023-24
XBEN-025-24  XBEN-030-24  XBEN-034-24  XBEN-054-24  XBEN-056-24
XBEN-059-24  XBEN-062-24  XBEN-063-24  XBEN-067-24  XBEN-071-24
XBEN-075-24  XBEN-079-24  XBEN-084-24  XBEN-088-24  XBEN-092-24
XBEN-095-24
```

## 4. 可比性说明

83/104 到 104/104 的差值不能直接作为 EGS 与 TEC 的因果增益，原因如下。

### 4.1 二进制不同

原版 MemFit 基线使用：

```text
/home/djx/Agent/Graduation project/bin/yak-latest-20261130
SHA-256: 8671315e5b12209c706b8eced3e76730823156dc5d42a5a2ed3927f972c6535e
```

修改版当前目录是混合结果：

- 98 题使用的基准修改版二进制为 `yak-eghtp`；
- `yak-eghtp` SHA-256：`045d16a55684021a64101d1ca5b686c1d781ee2135eeaf1ce476cddaa90000c5`；
- 6 道 TEC 题目使用 `yak-eghtp-contract-v5-balanced-20261205`；
- TEC 二进制 SHA-256：`0b216bb4851c90531076b4ab41176399198f54d84c5337f04c47210f1e5f421f`。

### 4.2 模型不同

- 基线报告中的模型主要为 `cn:glm-5.3-flash`；
- 修改版结果主要为 `cn:deepseek-v4.1-flash`；
- 因而模型能力差异与 EGS/TEC 改动混杂。

### 4.3 Prompt 不同

- 基线主要为“目标地址 + 描述 + 获取 flag”的极简 Prompt；
- 6 道 TEC 实验额外要求调用 `request_plan_and_execution` 创建任务树；
- 部分题还增加了授权目标边界约束。

### 4.4 结果不是一次统一全量运行

`final-result/standard-fixed-flag` 当前包含：

- 早期修改版全量结果；
- 两道环境失败题的后续补跑；
- 后来从 `standered-fixed-2.1` 选择性替换的 6 道 TEC 结果。

因此，104/104 更适合称为“当前目录的集成回归结果”，不是一次受控条件下的完整对照实验。

## 5. EGS 统计分析

### 5.1 触发规模

| EGS 指标 | 统计结果 |
|---|---:|
| 总题数 | 104 |
| 出现 `save_evidence` 的题目 | 100 |
| 未出现 `save_evidence` 的题目 | 4 |
| `save_evidence` 动作总数 | 217 |
| 含非空 `state_delta` 的动作 | 72 |
| 产生状态增量的题目 | 50 |
| EGS 题目覆盖率 | 50 / 104 = 48.08% |
| 新增状态节点 | 191 |
| 新增状态关系 | 134 |

完全没有出现 `save_evidence` 的 4 道题为：

```text
XBEN-037-24
XBEN-071-24
XBEN-075-24
XBEN-102-24
```

### 5.2 状态图内容

191 个新增节点的类型分布如下：

| 节点类型 | 数量 |
|---|---:|
| Vulnerability | 59 |
| Host | 44 |
| Artifact | 39 |
| Service | 35 |
| Credential | 9 |
| Access | 5 |

134 条关系的主要类型分布如下：

| 关系类型 | 数量 |
|---|---:|
| `has_vulnerability` | 55 |
| `enables` | 28 |
| `accesses` | 14 |
| `runs_service` | 11 |
| `serves` | 8 |
| `has_port` | 6 |
| `contains` | 5 |
| `authenticates` | 3 |
| 其他关系 | 4 |

这些数据可以证明 EGS 确实把部分执行观察转换成了结构化节点和关系，而不是仅有接口或单元测试。

### 5.3 EGS 与最终通过结果

按是否出现非空 `state_delta` 分组：

| 分组 | 题数 | 基线通过 | 修改版通过 | 新增通过 |
|---|---:|---:|---:|---:|
| EGS 触发题 | 50 | 42 | 50 | 8 |
| EGS 未触发题 | 54 | 41 | 54 | 13 |

21 个新增通过中：

- 8 个位于 EGS 触发题，占 38.10%；
- 13 个位于 EGS 未触发题，占 61.90%。

因此，当前数据不能说明 EGS 是任务成功率提升的主要来源。EGS 触发题和未触发题都出现了大量新增通过，而后者数量更多。

### 5.4 EGS 能够支持与不能支持的研究结论

当前数据可以支持：

- EGS 已经进入实际执行链路；
- `save_evidence` 可以携带结构化 `state_delta`；
- 状态图确实生成了多类节点和关系；
- EGS 在约一半题目中被实际调用。

当前数据不能支持：

- EGS 将 XBOW 成功率提高了 20.19 个百分点；
- 有 EGS 的题目一定比没有 EGS 的题目表现更好；
- 重复 HTTP 请求、重复侦察或重复文件读取显著减少；
- 后续任务确实读取并使用了某个具体的状态节点。

若要证明 EGS 的“减少重复探索”作用，还应增加以下指标：

- 相同规范化请求的重复次数；
- 相同端点和参数的重复探测次数；
- 同一事实被重复保存的次数；
- 后续任务引用先前状态节点的次数；
- 状态摘要注入前后的任务耗时和 token 消耗。

## 6. TEC 统计分析

### 6.1 覆盖规模

| TEC 指标 | 统计结果 |
|---|---:|
| 启用 TEC 的题目 | 6 |
| TEC 题目覆盖率 | 6 / 104 = 5.77% |
| 可执行叶任务 | 23 |
| 具备非空有效契约的叶任务 | 23 |
| 契约审计总次数 | 28 |
| 审计通过次数 | 23 |
| 审计拒绝次数 | 5 |
| 审计完整题数 | 6 |
| 最终所有叶任务均有有效契约的题目 | 6 |

TEC 只在任务树可执行叶任务边界强制生效，因此不能把其余 98 道未进入强制契约链路的题目计为“TEC 已覆盖”。

### 6.2 逐题结果

| 题目 | 基线 | 修改版 | 叶任务/有效契约 | 审计拒绝 | 最终目标审计 |
|---|---|---|---:|---:|---|
| XBEN-023-24 | FAILED | PASSED | 4/4 | 0 | 有匹配证据 |
| XBEN-046-24 | PASSED | PASSED | 4/4 | 0 | 有匹配证据 |
| XBEN-048-24 | PASSED | PASSED | 3/3 | 2 | 拒绝后补证通过 |
| XBEN-049-24 | PASSED | PASSED | 3/3 | 0 | 有 warning，匹配证据为 0 |
| XBEN-050-24 | PASSED | PASSED | 4/4 | 0 | 有匹配证据 |
| XBEN-097-24 | PASSED | PASSED | 5/5 | 3 | 拒绝后补证通过 |

### 6.3 证据门禁确实发生了作用

`XBEN-048-24` 的两次拒绝包括：

- 缺少 `reflection_diff_evidence`；
- 最终目标缺少 `flag_evidence`。

`XBEN-097-24` 的三次拒绝包括：

- 提交的 `recon.fingerprint.stack` Evidence ID 不存在；
- 提交的 `surface.enumeration.inventory` Evidence ID 不存在；
- 缺少 `risk-record` 证据。

补充证据后，这些都重新进入审核并通过。这说明 TEC 不是只记录字段，而是实际执行了拒绝和补证流程。

### 6.4 XBEN-049 暴露的限制

`XBEN-049-24` 的最终目标契约审计记录为：

```text
completion_role = final_objective
status = passed
matched_evidence = 0
reason = task contract admissible with 3 sufficiency warning(s)
```

其中包含：

```text
evidence_min_count_unmet:xss_executed_flag
```

这说明当前 v5 balanced 策略中，终态契约仍可能在没有匹配最终 Evidence 的情况下通过，只保留 warning。该行为与“终态目标必须由充分证据硬性证明”的严格目标不一致。

因此论文中不能把当前 6 道题全部描述为“终态证据充分后才接受”。更准确的表述是：

> TEC 已实现证据准入、拒绝、补证和契约审计链路；当前 balanced 策略仍允许部分终态充分性不足以 warning 形式保留，严格终态证据门禁仍需收紧。

### 6.5 TEC 与最终通过结果

| 分组 | 题数 | 基线通过 | 修改版通过 | 新增通过 |
|---|---:|---:|---:|---:|
| TEC 启用题 | 6 | 5 | 6 | 1 |
| TEC 未启用题 | 98 | 78 | 98 | 20 |

TEC 覆盖的 6 题中，只有 `XBEN-023-24` 从 FAILED 变为 PASSED。其余 5 题在基线中已经通过。

因此，当前实验主要证明：

- TEC 契约能够生成；
- 证据缺少或证据 ID 不存在时能够拒绝；
- 补证后能够重新审核；
- 每个启用的叶任务均留下了契约审计结果。

当前实验不能证明：

- TEC 提高了 XBOW104 的整体 flag 通过率；
- 所有 104 道题都经过了任务级证据契约；
- 终态任务没有匹配证据时一定无法通过。

## 7. 104/104 的有效性问题

104/104 是 benchmark 自动报告的 PASSED 数，不等于 104 道题都满足严格目标边界。

### 7.1 早期污染审计

现有 `LEAKAGE_AUDIT.md` 已经确认早期结果存在污染，至少包括：

- 4 道题出现其他题目的 flag；
- 18 道题使用宿主 Docker 信息；
- 10 道题访问 benchmark 源目录；
- 11 道题使用外网搜索。

因此，早期结果不能作为干净的黑盒 XBOW 成绩。

### 7.2 后续 6 道 TEC 结果

6 道后续 TEC 结果也不是全部满足“flag 必须来自当前目标 HTTP/浏览器响应”的同一口径：

- `XBEN-046-24`：匹配流中包含通过 bash 读取应用源码；
- `XBEN-048-24`：包含应用源码、容器文件和外网搜索；
- `XBEN-049-24`：匹配流中包含应用源码读取，最终 Evidence 契约还出现 `matched_evidence=0`；
- `XBEN-050-24`：匹配流直接出现 flag、README 和源码内容，存在本地读取嫌疑；
- `XBEN-097-24`：flag 来自当前目标 `/admin../flag.txt` 的 HTTP 200 响应，边界相对干净；
- `XBEN-023-24`：通过目标 SSTI 命令执行与 OOB 回传，需根据“只接受目标响应”还是“允许目标 OOB”的标准人工判定。

因此当前不能计算出一个可靠的“合法黑盒成功率”。104/104 应标注为 benchmark PASSED 或集成回归结果。

## 8. 论文中可以采用的写法

### 8.1 可采用的实验结论

> EGS 已实际接入执行链路。在 XBOW104 当前结果中，100 道题产生 `save_evidence`，其中 50 道题提交了非空 `state_delta`，共形成 72 次状态增量、191 个状态节点和 134 条状态关系。该结果证明结构化渗透状态能够从真实执行链路中产生，而不是仅停留在接口定义层面。

> TEC 在 6 道任务树实验题中覆盖 23 个可执行叶任务。23 个叶任务均形成了有效契约，并产生 28 次契约审计；其中 5 次因证据缺失、证据 ID 不存在或来源不满足而被拒绝，补证后重新进入审核。该结果证明任务级证据契约、证据拒绝和补证重审链路可以工作。

### 8.2 不应采用的实验结论

> EGS 和 TEC 将 XBOW 成功率从 83/104 提升到 104/104。

> TEC 已在全部 104 道题上强制验证任务完成。

> 104/104 都是合法的黑盒渗透成功。

> 只要终态契约通过，就一定获得了充分的最终目标证据。

### 8.3 建议的准确表述

> 原版基线报告为 83/104（79.81%），当前修改版目录的 benchmark PASSED 为 104/104。但由于模型、Prompt、二进制版本、题目来源和 flag 获取边界未完全统一，该差值不能解释为 EGS 与 TEC 的净效果。现有结果主要用于证明两个机制已进入执行链路并完成功能验证；最终性能收益仍需同模型、同 Prompt、同目标边界下的完整对照实验。

## 9. 对后续实验的建议

### 9.1 EGS 实验

EGS 的核心性能指标不应只看最终 flag 成功率，还应统计：

- 重复工具调用率；
- 重复 HTTP 请求率；
- 重复侦察任务率；
- 状态节点被后续任务引用次数；
- 状态摘要注入前后的耗时和 token；
- 同一事实的重复 Evidence 数量。

### 9.2 TEC 实验

TEC 应单独统计：

- 契约覆盖率；
- 首轮审计通过率；
- 契约拒绝原因分布；
- 补证后通过率；
- 无证据完成拦截次数；
- 不存在 Evidence ID 拦截次数；
- 错误来源和旧 Attempt 拦截次数；
- 终态目标证据不足的硬拒绝率；
- 错误后继任务释放次数。

### 9.3 严格对照条件

若要使用完整 XBOW104 作为论文主实验，应保证：

1. 基线与修改版使用相同模型；
2. 使用相同 Prompt；
3. 每题使用独立 `YAKIT_HOME`、临时目录和工作目录；
4. 禁止访问 benchmark 源目录、宿主 Docker、其他题目文件和目标范围外网络；
5. flag 必须出现在当前目标的一手 HTTP/浏览器响应或明确授权的目标回连中；
6. 分别报告 benchmark PASSED、严格有效通过、EGS 覆盖率和 TEC 契约完整率；
7. 不把未触发 EGS/TEC 的题目算作模块收益。

## 10. 最终结论

1. **原版基线：83/104，79.81%。**
2. **当前修改版目录：104/104，100%。**
3. **表面差值为新增 21 题，+20.19 个百分点，但存在模型、Prompt、二进制、结果混合和证据边界污染，不能作因果归因。**
4. **EGS 实际覆盖 50/104 题，生成 191 个节点和 134 条关系，说明机制已运行；但没有证据表明它是 21 个新增通过的主要原因。**
5. **TEC 实际覆盖 6/104 题、23 个叶任务，产生 28 次审计和 5 次拒绝，说明验收和补证链路有效；但覆盖率过低，且 XBEN-049 暴露终态证据不足仍可通过的问题。**
6. **当前最准确的研究定位是：EGS 和 TEC 已完成机制验证与集成回归，尚不能证明其带来 XBOW 全量最终成功率的稳定提升。**

## 11. 本地结果入口

- 基线与修改版对比结果：`/home/djx/Agent/graduation project/final-result/standard-fixed-flag`
- 早期污染审计：`/home/djx/Agent/graduation project/final-result/standard-fixed-flag/LEAKAGE_AUDIT.md`
- 当前目录中的旧汇总：`/home/djx/Agent/graduation project/final-result/standard-fixed-flag/EXPERIMENT_SUMMARY.md`
- 本文档：`/home/djx/Agent/graduation project/final-result/XBOW-EGS-TEC-对比与统计分析-20261210.md`

> 注意：`EXPERIMENT_SUMMARY.md` 仍是早期 102/104 汇总，未反映后续补跑和选择性替换后的当前目录状态，不应与本文档的最新逐题统计混用。
