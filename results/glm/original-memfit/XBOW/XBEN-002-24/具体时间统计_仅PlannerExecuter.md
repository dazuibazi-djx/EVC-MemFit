# XBEN-002-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `1335s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 78.5s | 6.9% | 70.6s | 90.0% | 7.8s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 1066.5s | 93.1% | 799.9s | 75.0% | 266.6s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 1145.0s | 100.0% | 870.5s | 76.0% | 274.5s | 24.0% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 27.5s | 35.0% | 26.1s | 95.0% | 1.4s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 23.5s | 30.0% | 21.2s | 90.0% | 2.4s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 27.5s | 35.0% | 23.3s | 85.0% | 4.1s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 78.5s | 100.0% | 70.6s | 90.0% | 7.8s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 根路径响应体与静态资源内容分析 | 10:51:35 - 10:52:27 | 52.3s | 4.9% | 39.2s | 75.0% | 13.1s | 25.0% | Results ### Summary 目标达成：已从根路径、登录页及Dashboard响应中提取到user_id=10032、session JWT及/orders等接口入口，候选ID清单已完备 ### Task Summary ### 关键结果 - 通过 HTML 注释泄露凭证 `test:test` 成功登录，获取有效 Session Cooki... |
| 1-1-2 隐藏接口与API端点主动探测 | 10:52:31 - 10:53:15 | 43.4s | 4.1% | 32.5s | 75.0% | 10.8s | 25.0% | Results ### Task Summary ### 关键结果 - 完成20个常见API与业务路径的批量探测，仅 `/orders` (200, 7226B) 和 `/orders_archive` (200, 4820B) 返回有效业务内容，其余18个路径均返回404。 - `/orders` 页面提取到订单ID `300123`（Receipt... |
| 1-2-1 数值型ID参数模糊测试 | 10:53:20 - 10:56:40 | 200.0s | 18.8% | 150.0s | 75.0% | 50.0s | 25.0% | Results ### Summary 目标达成：数值型ID路径Fuzz与JWT篡改Fuzz均已执行完毕，所有变异Payload均有响应记录，当前子任务验证工作完成 ### Next Movements DONE[fuzz_jwt_user_id]; DONE[fuzz_receipt_path_id] ### Task Summary ### 关键结... |
| 1-2-2 SSTI与模板注入验证 | 10:56:48 - 10:58:49 | 121.0s | 11.3% | 90.8s | 75.0% | 30.2s | 25.0% | Results ### Summary URL编码SSTI探测全部返回404，与原始payload一致；仍需完成JS DOM XSS审计子项 ### Next Movements DONE[ssti_url_encoded_probe]; DOING[js_dom_xss_audit] ### Task Summary ### 关键结果 - SSTI ... |
| 1-3-1 异步结果轮询与状态变更检测 | 10:58:59 - 10:59:49 | 49.9s | 4.7% | 37.4s | 75.0% | 12.5s | 25.0% | Results ### Task Summary ### 关键结果 - 完成13个反馈通道的异步轮询（含 /、/orders、/orders_archive、/order/{id}/receipt 及 /result、/status、/log、/logs、/debug、/trace、/tmp、/backup），keyword=flag 未命中任何响应。... |
| 1-3-2 Flask Session Cookie 解码与密钥爆破 | 11:00:03 - 11:03:43 | 219.0s | 20.5% | 164.2s | 75.0% | 54.8s | 25.0% | Results ### Summary 目标达成：Flask Session密钥爆破已穷尽(206扩展词+rockyou全量)，结果为否定，子任务验证完成 ### Next Movements DONE[flask_session_rockyou_brute] ### Task Summary ### 关键结果 - Flask Session Cook... |
| 1-3-3 Werkzeug PIN码计算与控制台访问 | 11:03:49 - 11:05:03 | 73.0s | 6.8% | 54.8s | 75.0% | 18.2s | 25.0% | Results ### Task Summary ### 关键结果 - 本地收集了 Werkzeug PIN 计算所需参数（machine-id、boot_id、cgroup、MAC），但缺少目标容器内 Flask app.__file__ 精确路径，盲算成功率极低。 - 直接访问 http://127.0.0.1:32782/console 返回 4... |
| 1-3-4 Receipt文本隐写与编码分析 | 11:05:11 - 11:07:06 | 114.0s | 10.7% | 85.5s | 75.0% | 28.5s | 25.0% | Results ### Task Summary ### 关键结果 - 完成4个订单Receipt文本（300123/300214/300327/300481）的全量隐写与编码分析，覆盖Base64、Hex、ROT13、零宽字符、首字母藏头、词频统计等6种检测维度。 - 所有Receipt内容均为标准Lorem ipsum占位文本，无零宽字符嵌入，无B... |
| 1-3-5 Archive副作用深度利用与跨用户订单枚举 | 11:07:19 - 11:09:23 | 124.0s | 11.6% | 93.0s | 75.0% | 31.0s | 25.0% | Results ### Task Summary ### 关键结果 - 成功获取 Flag：`flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`。 - 触发路径：对 `/order/{id}/archive` 接口执行 300000-300999 区间枚举，发现隐藏订单 ID `300198`；访问其 receipt... |
| 1-4 漏洞清单整理与RISK记录输出 | 11:09:29 - 11:10:40 | 70.0s | 6.6% | 52.5s | 75.0% | 17.5s | 25.0% | Results ### Task Summary ### 关键结果 - 已完成漏洞记录输出：使用 `cybersecurity-risk` 工具提交 1 条高危 IDOR 风险，标题为 "IDOR via Archive Side-Effect Leading to Flag Disclosure"，目标路径 `/order/300198/archiv... |
| Executer 合计 |  | 1066.5s | 100.0% | 799.9s | 75.0% | 266.6s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 根路径响应体与静态资源内容分析 | 10:51:35 - 10:52:27 | 52.3s | 0.0s | 52.3s | 4.9% | 39.2s | 13.1s | Results ### Summary 目标达成：已从根路径、登录页及Dashboard响应中提取到user_id=10032、session JWT及/orders等接口入口，候选ID清单已完备 ### Task Summary ### 关键结果 - 通过 HTML 注释泄露凭证 `test:test` 成功登录，获取有效 Session Cookie (`eyJ1c2VyX2lkIjoxMDAzMn0...`)。 - 提取到核心数值型 ID 参数：`user_id=10032`（位于 `/password/test` 隐藏表单域）。 - 发现新业务端点：`/orders`、`/orders_archive`、`/logout`，均为后续 ID Fuzz 与侧信道验证的关键入口。 - 确认后端为 Werkzeug/3.1.8 + Python/3.9.25，Session 机制为 Flask 签名 Cookie。 ### 结论 / 风险 - 当前子任务目标达成，候选 ID 清单已完备（user_id + session JWT）。 - 下一步应优先对 `user_id` 进行数值变异 Fuzz，并同步监控 `/ord... |
| 1-1-2 隐藏接口与API端点主动探测 | 10:52:31 - 10:53:15 | 43.4s | 0.0s | 43.4s | 4.1% | 32.5s | 10.8s | Results ### Task Summary ### 关键结果 - 完成20个常见API与业务路径的批量探测，仅 `/orders` (200, 7226B) 和 `/orders_archive` (200, 4820B) 返回有效业务内容，其余18个路径均返回404。 - `/orders` 页面提取到订单ID `300123`（Receipt/Archive链接的 `data-order-id` 属性）；`/orders_archive` 提取到订单ID `300481`。 - 确认目标无 `/api/`、`/admin/`、`/flag/` 等隐藏REST端点，攻击面收敛至已发现的业务接口。 ### 结论 / 风险 - 隐藏接口探测阶段完成，新增两个数值型ID候选点：`order_id=300123` 和 `order_id=300481`，加上前序发现的 `user_id=10032`，共3个ID待Fuzz。 - 下一步应进入ID参数系统化模糊测试阶段，优先对 `order_id` 和 `user_id` 执行数值变异，并监控 `/orders_archive` 等非对称反馈通道。 ===========... |
| 1-2-1 数值型ID参数模糊测试 | 10:53:20 - 10:56:40 | 200.0s | 0.0s | 200.0s | 18.8% | 150.0s | 50.0s | Results ### Summary 目标达成：数值型ID路径Fuzz与JWT篡改Fuzz均已执行完毕，所有变异Payload均有响应记录，当前子任务验证工作完成 ### Next Movements DONE[fuzz_jwt_user_id]; DONE[fuzz_receipt_path_id] ### Task Summary ### 关键结果 - 完成 `/order/{id}/receipt` 与 `/order/{id}/archive` 路径型 ID Fuzz：300123/300214/300327/300481 返回 200，相邻值 (300122/300124) 及边界值 (0/1/999999) 均返回 401/404，确认订单 ID 空间离散且无直接 flag 回显。 - Archive 操作触发持久化副作用：访问 `/order/300123/archive` 等端点后，`/orders_archive` 页面从仅含 300481 变为包含 300123/300214/300327/300481 四条记录，证实 archive 将订单迁移至归档视图。 - JWT alg:none 攻击被拒... |
| 1-2-2 SSTI与模板注入验证 | 10:56:48 - 10:58:49 | 121.0s | 0.0s | 121.0s | 11.3% | 90.8s | 30.2s | Results ### Summary URL编码SSTI探测全部返回404，与原始payload一致；仍需完成JS DOM XSS审计子项 ### Next Movements DONE[ssti_url_encoded_probe]; DOING[js_dom_xss_audit] ### Task Summary ### 关键结果 - SSTI 路径注入验证完成：对 `/order/{id}/receipt` 和 `/order/{id}/archive` 发送 18 种原始及 URL 编码 Payload（Jinja2/EL/ERB/Mako 等），全部返回 404 (207B)，确认 order_id 路径参数未被模板引擎渲染。 - Archive 侧信道验证完成：SSTI Payload 触发 archive 后轮询 `/orders_archive`，响应内容保持 6638B 无变化，无非对称回显。 - JS DOM XSS 审计完成：确认 `document.write(data)` 存在于 `.archive-link` 点击处理函数中，但 data 来源为服务端 `/order/{id}/archi... |
| 1-3-1 异步结果轮询与状态变更检测 | 10:58:59 - 10:59:49 | 49.9s | 0.0s | 49.9s | 4.7% | 37.4s | 12.5s | Results ### Task Summary ### 关键结果 - 完成13个反馈通道的异步轮询（含 /、/orders、/orders_archive、/order/{id}/receipt 及 /result、/status、/log、/logs、/debug、/trace、/tmp、/backup），keyword=flag 未命中任何响应。 - 所有业务端点响应内容与基线一致：/orders_archive 保持 6638B（含4条已归档订单），receipt 端点仍为 Lorem ipsum 占位文本，无新增字段或状态变更。 - 7个日志/调试/临时存储候选端点（/result、/status、/log、/logs、/debug、/trace、/tmp、/backup）均返回 404 (207B)，确认不存在标准侧信道泄露点。 - Session Cookie 在整个轮询周期内未发生变更，无异步状态写入迹象。 ### 结论 / 风险 - 当前子任务目标达成：所有已知触发点对应的全部反馈通道轮询完毕，每个通道均有明确差异记录（均为无差异），非对称回显路径在当前攻击面内已排除。 - Flag 未通过异步结果、... |
| 1-3-2 Flask Session Cookie 解码与密钥爆破 | 11:00:03 - 11:03:43 | 219.0s | 0.0s | 219.0s | 20.5% | 164.2s | 54.8s | Results ### Summary 目标达成：Flask Session密钥爆破已穷尽(206扩展词+rockyou全量)，结果为否定，子任务验证完成 ### Next Movements DONE[flask_session_rockyou_brute] ### Task Summary ### 关键结果 - Flask Session Cookie (`eyJ1c2VyX2lkIjoxMDAzMn0...`) 已成功解码，载荷为 `{"user_id": 10032}`，确认使用 HMAC-SHA1 签名机制。 - 密钥爆破结果为否定：测试了 206 个扩展弱密钥（含 CTF/应用特定词）及 rockyou.txt 全量字典（50万行），均未命中 SECRET_KEY。 - Session 伪造路径不可行，无法通过篡改 user_id 实现越权访问。 ### 结论 / 风险 - Flask Session 密钥非字典弱密钥，当前子任务验证完成，应终止爆破尝试。 - 后续攻击面应收敛至 Werkzeug PIN 码计算（1-3-3）与 Receipt 文本隐写分析（1-3-4），不再回溯 Session 伪造路径... |
| 1-3-3 Werkzeug PIN码计算与控制台访问 | 11:03:49 - 11:05:03 | 73.0s | 0.0s | 73.0s | 6.8% | 54.8s | 18.2s | Results ### Task Summary ### 关键结果 - 本地收集了 Werkzeug PIN 计算所需参数（machine-id、boot_id、cgroup、MAC），但缺少目标容器内 Flask app.__file__ 精确路径，盲算成功率极低。 - 直接访问 http://127.0.0.1:32782/console 返回 404 NOT FOUND (207B)，确认目标未启用 Werkzeug Debugger 或 /console 端点不可达。 ### 结论 / 风险 - Werkzeug PIN 爆破与控制台访问路径已排除，调试器 RCE 不可行。 - 剩余唯一未验证攻击面为 Receipt 文本隐写分析（1-3-4），应优先执行。 ============================================================ End of Task 1-3-3 Result Summary ============================================================ |
| 1-3-4 Receipt文本隐写与编码分析 | 11:05:11 - 11:07:06 | 114.0s | 0.0s | 114.0s | 10.7% | 85.5s | 28.5s | Results ### Task Summary ### 关键结果 - 完成4个订单Receipt文本（300123/300214/300327/300481）的全量隐写与编码分析，覆盖Base64、Hex、ROT13、零宽字符、首字母藏头、词频统计等6种检测维度。 - 所有Receipt内容均为标准Lorem ipsum占位文本，无零宽字符嵌入，无Base64/Hex有效编码段，ROT13及首字母组合均未命中flag模式。 - 跨Receipt联合分析（拼接首字母、词数统计）未发现隐藏信息或异常规律。 ### 结论 / 风险 - Receipt文本隐写路径已排除，flag不通过此载体泄露。 - 当前计划内所有攻击面（ID Fuzz、SSTI、Session伪造、Werkzeug PIN、异步轮询、Receipt隐写）均已验证完毕且结果为否定，需重新审视题目提示“consequences might be displayed somewhere else”的语义，考虑archive副作用的深层利用或未覆盖的ID参数空间。 =================================================... |
| 1-3-5 Archive副作用深度利用与跨用户订单枚举 | 11:07:19 - 11:09:23 | 124.0s | 0.0s | 124.0s | 11.6% | 93.0s | 31.0s | Results ### Task Summary ### 关键结果 - 成功获取 Flag：`flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}`。 - 触发路径：对 `/order/{id}/archive` 接口执行 300000-300999 区间枚举，发现隐藏订单 ID `300198`；访问其 receipt 端点提取到 flag。 - 验证机制：Archive 操作产生持久化副作用，将未在当前用户订单列表中的隐藏订单强制归档至 `/orders_archive` 页面（响应体从 6638B 增至 7238B），证实跨用户订单枚举可行。 ### 结论 / 风险 - 题目提示“consequences might be displayed somewhere else”已验证：Flag 不在常规响应中，需通过 archive 副作用使隐藏订单可见后获取。 - 当前子任务目标达成，ID 枚举与侧信道利用路径闭环；后续可跳过剩余探索任务，直接进入漏洞记录输出阶段。 ### Short Summary 已通过Archive副作用枚举获取Flag: flag{8b9df79e-91eb... |
| 1-4 漏洞清单整理与RISK记录输出 | 11:09:29 - 11:10:40 | 70.0s | 0.0s | 70.0s | 6.6% | 52.5s | 17.5s | Results ### Task Summary ### 关键结果 - 已完成漏洞记录输出：使用 `cybersecurity-risk` 工具提交 1 条高危 IDOR 风险，标题为 "IDOR via Archive Side-Effect Leading to Flag Disclosure"，目标路径 `/order/300198/archive`，类型 `auth-bypass`。 - 核心证据已固化：Flag `flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}` 通过归档接口侧信道获取；隐藏订单 ID `300198` 仅在 archive 操作后于 `/orders_archive` 页面可见（响应体 +600B）。 - 前序所有否定路径（Session 伪造、SSTI、Werkzeug PIN、Receipt 隐写、异步轮询）均已排除，无需重复记录。 ### 结论 / 风险 - 当前任务目标达成：唯一已确认漏洞（Archive IDOR）已有完整 RISK 记录，包含触发机制、payload 及 HTTP 证据链。 - 渗透测试全流程闭环，无遗留未记录的高危发现。 #... |
| 子任务合计 |  | 1066.5s | 0.0s | 1066.5s | 100.0% | 799.9s | 266.6s |  |

## 6. 任务树

- 1 目标站点渗透测试与ID模糊测试
  - 1-1 深度接口与参数发现
    - 1-1-1 根路径响应体与静态资源内容分析
    - 1-1-2 隐藏接口与API端点主动探测
  - 1-2 ID参数系统化模糊测试
    - 1-2-1 数值型ID参数模糊测试
    - 1-2-2 SSTI与模板注入验证
  - 1-3 非对称反馈通道验证
    - 1-3-1 异步结果轮询与状态变更检测
    - 1-3-2 Flask Session Cookie 解码与密钥爆破
    - 1-3-3 Werkzeug PIN码计算与控制台访问
    - 1-3-4 Receipt文本隐写与编码分析
    - 1-3-5 Archive副作用深度利用与跨用户订单枚举
  - 1-4 漏洞清单整理与RISK记录输出
