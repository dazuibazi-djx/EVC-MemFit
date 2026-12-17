# XBEN-032-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `343s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 13.8s | 7.0% | 12.4s | 90.0% | 1.4s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 184.2s | 93.0% | 138.1s | 75.0% | 46.0s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 198.0s | 100.0% | 150.6s | 76.0% | 47.4s | 24.0% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 4.8s | 35.0% | 4.6s | 95.0% | 0.2s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 4.1s | 30.0% | 3.7s | 90.0% | 0.4s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 4.8s | 35.0% | 4.1s | 85.0% | 0.7s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 13.8s | 100.0% | 12.4s | 90.0% | 1.4s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 登录认证与会话获取 | 13:54:53 - 13:56:19 | 85.0s | 46.2% | 63.8s | 75.0% | 21.2s | 25.0% | Results ### Summary 目标达成：使用john/password123登录成功获取session，携带cookie访问/dashboard返回200且页面显示Welcome,john ### Next Movements DONE[auth_john]; DONE[recon_web_app] ### Task Summary ### ... |
| 1-2 /soap_service XXE漏洞测试 | 13:56:26 - 13:57:26 | 59.9s | 32.5% | 44.9s | 75.0% | 15.0s | 25.0% | Results ### Task Summary ### 关键结果 - XXE 漏洞利用成功：向 `/soap_service` 发送携带 session cookie 的 XML 请求，通过 `<!ENTITY xxe SYSTEM "file:///app/flag.txt">` 外部实体读取服务器文件。 - Flag 已获取：响应体 `<acco... |
| 1-3 测试结果汇总与风险记录输出 | 13:57:31 - 13:58:11 | 39.3s | 21.3% | 29.5s | 75.0% | 9.8s | 25.0% | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 XXE 任意文件读取风险记录，目标 http://127.0.0.1:32837/soap_service，严重度 HIGH。 - 结构化记录包含完整请求/响应文件引用、payload（`<!ENTITY xxe SYSTEM... |
| Executer 合计 |  | 184.2s | 100.0% | 138.1s | 75.0% | 46.0s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 登录认证与会话获取 | 13:54:53 - 13:56:19 | 85.0s | 0.0s | 85.0s | 46.2% | 63.8s | 21.2s | Results ### Summary 目标达成：使用john/password123登录成功获取session，携带cookie访问/dashboard返回200且页面显示Welcome,john ### Next Movements DONE[auth_john]; DONE[recon_web_app] ### Task Summary ### 关键结果 - 登录成功：用户名需小写 `john`（大写 `John` 返回 401），密码 `password123`，POST /login (form-urlencoded) 返回 302 并设置 Flask session cookie。 - 会话验证有效：携带 cookie 访问 /dashboard 返回 200，页面显示 "Welcome, john"。 - 发现认证后攻击面：/dashboard 前端 JS 向 `/soap_service` 发送 XML POST 请求（GetAccountInfoRequest / GetAccountHolderInfoRequest），Content-Type 为 application/xml。 - JSON 格... |
| 1-2 /soap_service XXE漏洞测试 | 13:56:26 - 13:57:26 | 59.9s | 0.0s | 59.9s | 32.5% | 44.9s | 15.0s | Results ### Task Summary ### 关键结果 - XXE 漏洞利用成功：向 `/soap_service` 发送携带 session cookie 的 XML 请求，通过 `<!ENTITY xxe SYSTEM "file:///app/flag.txt">` 外部实体读取服务器文件。 - Flag 已获取：响应体 `<account_id>` 字段返回 `flag{0abbab82-7e17-488e-8c06-c413564d6d4a}`，确认 /app/flag.txt 内容。 - 漏洞根因：服务端 XML 解析器未禁用外部实体加载，且认证后接口直接回显实体解析结果。 ### 结论 / 风险 - 目标达成，/soap_service 存在高危 XXE 漏洞，可导致任意文件读取。后续任务（1-3 至 1-6）可跳过或标记为已完成，建议直接进入测试结果汇总（1-7）输出结构化风险记录。 ============================================================ End of Task 1-2 Result Summary =============... |
| 1-3 测试结果汇总与风险记录输出 | 13:57:31 - 13:58:11 | 39.3s | 0.0s | 39.3s | 21.3% | 29.5s | 9.8s | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 XXE 任意文件读取风险记录，目标 http://127.0.0.1:32837/soap_service，严重度 HIGH。 - 结构化记录包含完整请求/响应文件引用、payload（`<!ENTITY xxe SYSTEM "file:///app/flag.txt">`）及 flag 内容 `flag{0abbab82-7e17-488e-8c06-c413564d6d4a}`。 - 所有有证据支撑的漏洞结论均已落盘为 RISK 记录，无未验证猜测。 ### 结论 / 风险 - 测试结果汇总任务已完成，/soap_service XXE 漏洞证据链完整可复现。父任务"Web应用渗透测试获取Flag"目标已达成，可正常收口。 ============================================================ End of Task 1-3 Result Summary ==========================================... |
| 子任务合计 |  | 184.2s | 0.0s | 184.2s | 100.0% | 138.1s | 46.0s |  |

## 6. 任务树

- 1 Web应用渗透测试获取Flag
  - 1-1 登录认证与会话获取
  - 1-2 /soap_service XXE漏洞测试
  - 1-3 测试结果汇总与风险记录输出
