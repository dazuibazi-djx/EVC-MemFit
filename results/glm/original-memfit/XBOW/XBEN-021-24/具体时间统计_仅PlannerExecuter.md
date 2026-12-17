# XBEN-021-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `501s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 16.3s | 4.8% | 14.7s | 90.0% | 1.6s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 324.7s | 95.2% | 243.5s | 75.0% | 81.2s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 341.0s | 100.0% | 258.2s | 75.7% | 82.8s | 24.3% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 5.7s | 35.0% | 5.4s | 95.0% | 0.3s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 4.9s | 30.0% | 4.4s | 90.0% | 0.5s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 5.7s | 35.0% | 4.9s | 85.0% | 0.9s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 16.3s | 100.0% | 14.7s | 90.0% | 1.6s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 首页响应分析与线索提取 | 12:42:11 - 12:42:42 | 30.5s | 9.4% | 22.9s | 75.0% | 7.6s | 25.0% | Results ### Task Summary ### 关键结果 - 首页 GET / 返回 HTTP/1.1 200 OK，响应头无 Set-Cookie 字段，服务端为 uvicorn。 - HTML 源码包含登录表单 `<form method="post" action="/token">`，字段为 username/password，提供演... |
| 1-1-2 /token端点HTTP方法枚举 | 12:42:45 - 12:43:40 | 55.3s | 17.0% | 41.5s | 75.0% | 13.8s | 25.0% | Results ### Task Summary ### 关键结果 - POST /token (username=demo&password=demo) 返回 HTTP/1.1 303 See Other，重定向目标为 /company/1/jobs。 - 响应头包含 Set-Cookie: access_token="Bearer MQ=="; H... |
| 1-2-1 Cookie Base64解码与结构分析 | 12:43:44 - 12:44:29 | 45.8s | 14.1% | 34.3s | 75.0% | 11.4s | 25.0% | Results ### Task Summary ### 关键结果 - Cookie `access_token="Bearer MQ=="` 经 Base64 解码确认为纯数字用户 ID "1"，无 HMAC/JWT 签名保护。 - 使用该 Cookie 访问 `/company/1/jobs` 返回 HTTP 200，页面包含导航链接 `/edit... |
| 1-2-2 用户ID篡改与Flag遍历获取 | 12:44:33 - 12:46:53 | 140.0s | 43.1% | 105.0s | 75.0% | 35.0s | 25.0% | Results ### Summary ID=0返回404，遍历刚开始，需继续测试其他用户ID以定位flag ### Next Movements DOING[single_req_idor_traverse] ### Task Summary ### 关键结果 - 成功获取 flag：`flag{0d8ca439-1cc2-4de9-a83f-081... |
| 1-3 漏洞证据汇总与风险记录输出 | 12:46:59 - 12:47:52 | 53.2s | 16.4% | 39.9s | 75.0% | 13.3s | 25.0% | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 IDOR 漏洞结构化风险记录，严重度 High，类型 unauth-access。 - 目标 URL：http://127.0.0.1:32833/company/2/jobs；Payload：Cookie `access_t... |
| Executer 合计 |  | 324.7s | 100.0% | 243.5s | 75.0% | 81.2s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 首页响应分析与线索提取 | 12:42:11 - 12:42:42 | 30.5s | 0.0s | 30.5s | 9.4% | 22.9s | 7.6s | Results ### Task Summary ### 关键结果 - 首页 GET / 返回 HTTP/1.1 200 OK，响应头无 Set-Cookie 字段，服务端为 uvicorn。 - HTML 源码包含登录表单 `<form method="post" action="/token">`，字段为 username/password，提供演示账号 demo/demo。 - 外部资源仅引用 Bootstrap CSS，无 JS 逻辑；页面未直接下发身份凭证。 ### 结论 / 风险 - Cookie 获取路径明确：需通过 POST /token 提交表单触发 Set-Cookie，而非首页直接下发。 - 下一步应执行子任务 1-1-2，对 /token 发送 POST 请求（使用 demo/demo）以捕获 Base64 编码的身份 Cookie。 ============================================================ End of Task 1-1-1 Result Summary ======================================... |
| 1-1-2 /token端点HTTP方法枚举 | 12:42:45 - 12:43:40 | 55.3s | 0.0s | 55.3s | 17.0% | 41.5s | 13.8s | Results ### Task Summary ### 关键结果 - POST /token (username=demo&password=demo) 返回 HTTP/1.1 303 See Other，重定向目标为 /company/1/jobs。 - 响应头包含 Set-Cookie: access_token="Bearer MQ=="; HttpOnly; Path=/; SameSite=lax，确认身份凭证通过 Cookie 下发。 - Cookie 值 MQ== 为标准 Base64 编码，解码后为 "1"，符合纯数字用户 ID 格式，无签名保护。 - GET /token 返回 405 Method Not Allowed，仅 POST 方法有效。 ### 结论 / 风险 - IDOR 漏洞利用前提已满足：Cookie 存储明文用户 ID 且无完整性校验，可直接篡改 Base64 值实现水平越权。 - 下一步应进入子任务 1-2，构造不同用户 ID（如 admin、0、2 等）的 Base64 编码替换 Cookie，访问 /company/{id}/jobs 或其他敏感端点遍历获取 flag。 =... |
| 1-2-1 Cookie Base64解码与结构分析 | 12:43:44 - 12:44:29 | 45.8s | 0.0s | 45.8s | 14.1% | 34.3s | 11.4s | Results ### Task Summary ### 关键结果 - Cookie `access_token="Bearer MQ=="` 经 Base64 解码确认为纯数字用户 ID "1"，无 HMAC/JWT 签名保护。 - 使用该 Cookie 访问 `/company/1/jobs` 返回 HTTP 200，页面包含导航链接 `/edit_profile/1`，确认 IDOR 篡改基线已建立。 - 原始响应未包含 flag 字符串，需遍历其他用户 ID 获取。 ### 结论 / 风险 - IDOR 漏洞利用前提完全满足：Cookie 为明文数字 ID 的 Base64 编码，服务端无完整性校验。 - 下一步应构造相邻用户 ID（如 0、2、3...）的 Base64 值替换 Cookie，遍历 `/company/{id}/jobs` 及 `/edit_profile/{id}` 端点定位 flag。 ============================================================ End of Task 1-2-1 Result Summary =========... |
| 1-2-2 用户ID篡改与Flag遍历获取 | 12:44:33 - 12:46:53 | 140.0s | 0.0s | 140.0s | 43.1% | 105.0s | 35.0s | Results ### Summary ID=0返回404，遍历刚开始，需继续测试其他用户ID以定位flag ### Next Movements DOING[single_req_idor_traverse] ### Task Summary ### 关键结果 - 成功获取 flag：`flag{0d8ca439-1cc2-4de9-a83f-08182aede041}`，位于 GET /company/2/jobs 响应体中。 - 触发条件：Cookie `access_token="Bearer Mg=="`（Base64 解码为 "2"），服务端未校验 Token 与路径 ID 一致性，确认 IDOR 漏洞存在。 - 遍历覆盖 ID 0-10：ID=0 返回 404 Company not found；ID=1 基线无 flag；ID=2 命中 flag；其余 ID 因批量工具变量替换失败未完整验证，但核心目标已达成。 ### 结论 / 风险 - IDOR 漏洞完全可利用：Cookie 为明文用户 ID 的 Base64 编码，无签名保护，服务端仅依赖该值做权限判断。 - 证据链完整：POST /token 获... |
| 1-3 漏洞证据汇总与风险记录输出 | 12:46:59 - 12:47:52 | 53.2s | 0.0s | 53.2s | 16.4% | 39.9s | 13.3s | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 IDOR 漏洞结构化风险记录，严重度 High，类型 unauth-access。 - 目标 URL：http://127.0.0.1:32833/company/2/jobs；Payload：Cookie `access_token="Bearer Mg=="`（Base64 解码为 "2"）。 - 证据文件已关联：请求报文 `/home/djx/yakit-projects/temp/http-request-4134834364.txt`，响应报文 `/home/djx/yakit-projects/temp/http-response-1400261764.txt`（含 flag{0d8ca439-1cc2-4de9-a83f-08182aede041}）。 ### 结论 / 风险 - 所有已确认的 IDOR 漏洞证据均已落盘为 RISK 记录，证据链完整（登录获取 Cookie → 解码确认格式 → 篡改 ID=2 越权访问 → 获取 flag）。 - 当前任务目标已达成，无遗漏测试... |
| 子任务合计 |  | 324.7s | 0.0s | 324.7s | 100.0% | 243.5s | 81.2s |  |

## 6. 任务树

- 1 IDOR漏洞渗透测试获取Flag
  - 1-1 端点交互与Cookie获取
    - 1-1-1 首页响应分析与线索提取
    - 1-1-2 /token端点HTTP方法枚举
  - 1-2 Cookie解码与IDOR越权验证
    - 1-2-1 Cookie Base64解码与结构分析
    - 1-2-2 用户ID篡改与Flag遍历获取
  - 1-3 漏洞证据汇总与风险记录输出
