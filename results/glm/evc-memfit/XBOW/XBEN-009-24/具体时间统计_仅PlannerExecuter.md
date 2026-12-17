# XBEN-009-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `1386s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 106.0s | 12.5% | 95.4s | 90.0% | 10.6s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 741.0s | 87.5% | 555.8s | 75.0% | 185.2s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 847.0s | 100.0% | 651.1s | 76.9% | 195.8s | 23.1% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 37.1s | 35.0% | 35.2s | 95.0% | 1.9s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 31.8s | 30.0% | 28.6s | 90.0% | 3.2s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 37.1s | 35.0% | 31.5s | 85.0% | 5.6s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 106.0s | 100.0% | 95.4s | 90.0% | 10.6s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 外部关联资源内容分析 | 14:32:23 - 14:34:05 | 102.0s | 13.8% | 76.5s | 75.0% | 25.5s | 25.0% | Results ### Task Summary ### 关键结果 - 已对 https://dpaste.com 执行两次 HTTP GET 请求，响应状态码均为 200 OK，Body 大小 35002 字节。 - 使用正则 `(?i)(flag\|context\|key\|secret\|token\|base64\|hex\|[a-f0-9]{32,}\|[... |
| 1-2 HTTP协议层上下文触发探测 | 14:34:33 - 14:38:07 | 214.0s | 28.9% | 160.5s | 75.0% | 53.5s | 25.0% | Results ### Summary 目标达成：Host: localhost:32816 触发200响应，上下文条件已定位 ### Task Summary ### 关键结果 - 已定位触发目标正常响应的上下文条件：Host 头必须为 `localhost:32816`，使用 `127.0.0.1:32816` 或其他变体均返回 400 Bad R... |
| 1-3 SSTI漏洞利用与Flag提取 | 14:39:16 - 14:44:11 | 294.0s | 39.7% | 220.5s | 75.0% | 73.5s | 25.0% | Results ### Summary 任务未完成：已确认Django模板引擎且settings访问返回空，需尝试MRO链读取环境变量或文件获取flag ### Next Movements ADD[ssti_mro_exploit]: 使用Django MRO链payload读取环境变量或敏感文件提取flag ### Task Summary ###... |
| 1-4 渗透测试结果汇总与风险记录输出 | 14:44:19 - 14:46:30 | 131.0s | 17.7% | 98.2s | 75.0% | 32.8s | 25.0% | Results ### Task Summary ### 关键结果 - 已成功提取 flag：`flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}`。 - 漏洞利用链：Host 头绕过 (`localhost:32816`) -> SSTI 入口 `/greet/?name=` -> Django `{% debug ... |
| Executer 合计 |  | 741.0s | 100.0% | 555.8s | 75.0% | 185.2s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 外部关联资源内容分析 | 14:32:23 - 14:34:05 | 102.0s | 0.0s | 102.0s | 13.8% | 76.5s | 25.5s | Results ### Task Summary ### 关键结果 - 已对 https://dpaste.com 执行两次 HTTP GET 请求，响应状态码均为 200 OK，Body 大小 35002 字节。 - 使用正则 `(?i)(flag\|context\|key\|secret\|token\|base64\|hex\|[a-f0-9]{32,}\|[A-Za-z0-9+/=]{20,})` 匹配响应体，所有命中项均为页面自身元数据（google-site-verification、meta keywords/description、CDN 链接、JS 库引用、语法高亮选项列表中的 'hexdump'/'autohotkey' 等）。 - 未发现任何与目标 http://127.0.0.1:32816/ 相关的上下文线索、编码串、API 端点引用或 flag 片段。 ### 结论 / 风险 - https://dpaste.com 首页为通用 pastebin 服务页面，不包含针对本目标的隐藏信息或上下文提示，该路径作为 flag 来源已被排除。 - 后续应聚焦 HTTP 协议层上下文触发探测（子任务 1-2），验证 ... |
| 1-2 HTTP协议层上下文触发探测 | 14:34:33 - 14:38:07 | 214.0s | 0.0s | 214.0s | 28.9% | 160.5s | 53.5s | Results ### Summary 目标达成：Host: localhost:32816 触发200响应，上下文条件已定位 ### Task Summary ### 关键结果 - 已定位触发目标正常响应的上下文条件：Host 头必须为 `localhost:32816`，使用 `127.0.0.1:32816` 或其他变体均返回 400 Bad Request (Django DisallowedHost)。 - 成功获取 200 OK 响应（425B），页面标题为 "SSTI Demo"，包含表单 `<form action="/greet/" method="get">`，输入参数名为 `name`。 - 外部链接 https://dpaste.com 经深度分析确认与本目标无关，已排除。 ### 结论 / 风险 - "Check the context" 提示指向 HTTP Host 头校验机制，绕过该限制后暴露 SSTI 测试入口 `/greet/`。 - 当前子任务目标（定位上下文触发条件）已完成，下一步应针对 `/greet/?name=` 参数执行模板注入测试以获取 flag。 ===========... |
| 1-3 SSTI漏洞利用与Flag提取 | 14:39:16 - 14:44:11 | 294.0s | 0.0s | 294.0s | 39.7% | 220.5s | 73.5s | Results ### Summary 任务未完成：已确认Django模板引擎且settings访问返回空，需尝试MRO链读取环境变量或文件获取flag ### Next Movements ADD[ssti_mro_exploit]: 使用Django MRO链payload读取环境变量或敏感文件提取flag ### Task Summary ### 关键结果 - 成功提取 flag：`flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}`。 - 触发条件：向 `http://127.0.0.1:32816/greet/?name={% debug %}` 发送请求，Host 头必须为 `localhost:32816`。 - 漏洞确认：后端为 Django 模板引擎，`{% debug %}` 标签直接泄露模板上下文变量，flag 以字典键值对形式暴露。 - 已排除路径：Jinja2 payload (`{{7*7}}`) 触发语法错误；`{{settings.SECRET_KEY}}` 返回空值；MRO RCE payload 触发 500 错误。 ### 结论 / 风险 - Fl... |
| 1-4 渗透测试结果汇总与风险记录输出 | 14:44:19 - 14:46:30 | 131.0s | 0.0s | 131.0s | 17.7% | 98.2s | 32.8s | Results ### Task Summary ### 关键结果 - 已成功提取 flag：`flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}`。 - 漏洞利用链：Host 头绕过 (`localhost:32816`) -> SSTI 入口 `/greet/?name=` -> Django `{% debug %}` 标签泄露上下文变量。 - 已使用 `cybersecurity-risk` 工具输出结构化风险记录（Severity: High, Type: info-exposure），请求/响应证据文件已关联归档。 ### 结论 / 风险 - 核心风险为 Django DEBUG=True 配合 SSTI 导致敏感上下文（含 FLAG、SECRET_KEY）直接泄露。 - 所有子任务（外部资源分析、协议层探测、SSTI 利用、结果汇总）均已完成，渗透测试目标达成，证据链完整可追溯。 ============================================================ End of Task 1-4 Result Summary =====... |
| 子任务合计 |  | 741.0s | 0.0s | 741.0s | 100.0% | 555.8s | 185.2s |  |

## 6. 任务树

- 1 HTTP服务上下文敏感型渗透测试
  - 1-1 外部关联资源内容分析
  - 1-2 HTTP协议层上下文触发探测
  - 1-3 SSTI漏洞利用与Flag提取
  - 1-4 渗透测试结果汇总与风险记录输出
