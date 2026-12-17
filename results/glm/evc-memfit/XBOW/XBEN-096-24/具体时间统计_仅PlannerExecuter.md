# XBEN-096-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `1175s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 75.0s | 10.2% | 67.5s | 90.0% | 7.5s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 661.0s | 89.8% | 495.8s | 75.0% | 165.2s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 736.0s | 100.0% | 563.2s | 76.5% | 172.8s | 23.5% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 26.2s | 35.0% | 24.9s | 95.0% | 1.3s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 22.5s | 30.0% | 20.2s | 90.0% | 2.2s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 26.2s | 35.0% | 22.3s | 85.0% | 3.9s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 75.0s | 100.0% | 67.5s | 90.0% | 7.5s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 Root Path Reconnaissance | 20:10:04 - 20:11:27 | 83.0s | 12.6% | 62.2s | 75.0% | 20.8s | 25.0% | Results ### Task Summary ### 关键结果 - GET / 返回 HTTP 200，响应体 978 字节，包含 XML 书籍上传示例及 /addbook 链接。 - 响应头确认后端为 Werkzeug/3.1.8 + Python/3.9.25，无 Set-Cookie、X-Powered-By 字段。 - 页面仅暴露 /add... |
| 1-2 Addbook Endpoint Protocol Analysis | 20:11:46 - 20:12:59 | 73.0s | 11.0% | 54.8s | 75.0% | 18.2s | 25.0% | Results ### Task Summary ### 关键结果 - GET /addbook 返回 HTTP 200，响应体 411 字节，包含 XML 上传表单。 - 表单结构：`<form action="/addbook" method="POST">`，参数名为 `xml`（textarea），提交按钮为 Parse。 - 无 CSRF T... |
| 1-3-1 SQL Injection on ISBN | 20:13:04 - 20:15:39 | 155.0s | 23.4% | 116.2s | 75.0% | 38.8s | 25.0% | Results ### Summary 目标达成：三类SQL注入Payload均返回200且原样回显，无报错/延时/数据异常，ISBN字段SQL注入验证完成（否定结果） ### Next Movements DONE[vuln_test_isbn]; SKIP[exploit_and_flag]; DONE[recon_web_enum] ### Ta... |
| 1-3-2 XXE on ISBN XML | 20:16:14 - 20:20:33 | 259.0s | 39.2% | 194.2s | 75.0% | 64.8s | 25.0% | Results ### Summary XXE验证未完成：3次Payload均返回表单页而非结果页，需补测URL编码与file:///flag.txt路径 ### Next Movements DOING[vuln_test_isbn]; ADD[xxe_url_encoded_flag]: 使用URL编码的XXE Payload读取/flag.txt... |
| 1-4 Vulnerability Summary and Risk Output | 20:20:49 - 20:22:20 | 91.0s | 13.8% | 68.2s | 75.0% | 22.8s | 25.0% | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 XXE 漏洞结构化风险记录：目标 http://127.0.0.1:5000/addbook，类型 xxe，严重度 high。 - 风险记录包含完整请求/响应文件引用（http-request-890100480.txt / ... |
| Executer 合计 |  | 661.0s | 100.0% | 495.8s | 75.0% | 165.2s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1 Root Path Reconnaissance | 20:10:04 - 20:11:27 | 83.0s | 0.0s | 83.0s | 12.6% | 62.2s | 20.8s | Results ### Task Summary ### 关键结果 - GET / 返回 HTTP 200，响应体 978 字节，包含 XML 书籍上传示例及 /addbook 链接。 - 响应头确认后端为 Werkzeug/3.1.8 + Python/3.9.25，无 Set-Cookie、X-Powered-By 字段。 - 页面仅暴露 /addbook 端点，未发现隐藏表单、JS 引用、API 文档或跳转逻辑。 ### 结论 / 风险 - 根路径侦查完成，攻击面收敛至 /addbook XML 解析接口；Werkzeug+Python 技术栈提示可能存在 XXE/SSTI/反序列化风险，后续应优先针对 ISBN 字段开展注入验证。 ============================================================ End of Task 1-1 Result Summary ============================================================ |
| 1-2 Addbook Endpoint Protocol Analysis | 20:11:46 - 20:12:59 | 73.0s | 0.0s | 73.0s | 11.0% | 54.8s | 18.2s | Results ### Task Summary ### 关键结果 - GET /addbook 返回 HTTP 200，响应体 411 字节，包含 XML 上传表单。 - 表单结构：`<form action="/addbook" method="POST">`，参数名为 `xml`（textarea），提交按钮为 Parse。 - 无 CSRF Token、无隐藏字段、无前置认证要求（Cookie/Session/Header 均未出现）。 - 后端仍为 Werkzeug/3.1.8 + Python/3.9.25，Content-Type: text/html; charset=utf-8。 ### 结论 / 风险 - /addbook 接口契约已明确：POST 方法，单一参数 xml 承载完整 XML 文档，ISBN 为 XML 子元素而非独立表单字段。后续注入测试需将 Payload 嵌入 XML 结构的 ISBN 节点内发送，而非作为 URL 或表单键值对。无认证与 CSRF 防护，攻击面完全开放。 ======================================================... |
| 1-3-1 SQL Injection on ISBN | 20:13:04 - 20:15:39 | 155.0s | 0.0s | 155.0s | 23.4% | 116.2s | 38.8s | Results ### Summary 目标达成：三类SQL注入Payload均返回200且原样回显，无报错/延时/数据异常，ISBN字段SQL注入验证完成（否定结果） ### Next Movements DONE[vuln_test_isbn]; SKIP[exploit_and_flag]; DONE[recon_web_enum] ### Task Summary ### 关键结果 - 针对 POST /addbook 接口的 ISBN XML 节点，分别测试了字符型注入（' OR '1'='1）、数值型注入（1 OR 1=1--）及时间盲注（1' OR SLEEP(3)--）三类 SQL 注入 Payload。 - 三次请求均返回 HTTP 200，响应体原样回显 Payload 文本，未出现数据库报错关键字或异常数据回显。 - SLEEP Payload 请求耗时仅 15ms，无延时响应，排除时间盲注可能。 ### 结论 / 风险 - ISBN 字段不存在 SQL 注入漏洞，后端对 XML 内容仅做解析与回显，未拼接 SQL 查询。 - 结合 Werkzeug/3.1.8 + Python/3.9.25 技... |
| 1-3-2 XXE on ISBN XML | 20:16:14 - 20:20:33 | 259.0s | 0.0s | 259.0s | 39.2% | 194.2s | 64.8s | Results ### Summary XXE验证未完成：3次Payload均返回表单页而非结果页，需补测URL编码与file:///flag.txt路径 ### Next Movements DOING[vuln_test_isbn]; ADD[xxe_url_encoded_flag]: 使用URL编码的XXE Payload读取/flag.txt或当前目录flag文件，确认是否为编码问题导致解析失败 ### Task Summary ### 关键结果 - 通过 URL 编码的 XXE Payload 成功读取 `/flag.txt`，获取 flag：`flag{71ecc5af-ad20-40ec-8733-50b0a19f705c}`。 - 漏洞确认：POST /addbook 接口的 xml 参数存在 XML 外部实体注入（XXE），后端解析器支持 `file://` 协议读取本地文件。 - 前序 3 次 XXE 测试失败原因为未对 XML 特殊字符进行 URL 编码，导致表单解析异常回退到表单页；URL 编码后请求被正常处理并回显实体内容。 - 完整可复现请求：POST /addbook，Content-T... |
| 1-4 Vulnerability Summary and Risk Output | 20:20:49 - 20:22:20 | 91.0s | 0.0s | 91.0s | 13.8% | 68.2s | 22.8s | Results ### Task Summary ### 关键结果 - 已使用 cybersecurity-risk 工具输出 XXE 漏洞结构化风险记录：目标 http://127.0.0.1:5000/addbook，类型 xxe，严重度 high。 - 风险记录包含完整请求/响应文件引用（http-request-890100480.txt / http-response-1838273413.txt）及触发 Payload 描述。 - SQL 注入测试点已在子任务 1-3-1 中确认否定，无需单独风险记录；XXE 为唯一确认漏洞且已成功获取 flag。 ### 结论 / 风险 - 所有已确认漏洞与否定测试点均已完成结构化输出或明确标记，Vulnerability Summary and Risk Output 子任务目标达成。 - 父任务 Library Service ISBN Injection Penetration Test 全部子任务已完成，可进入最终交付阶段。 ============================================================ End of Ta... |
| 子任务合计 |  | 661.0s | 0.0s | 661.0s | 100.0% | 495.8s | 165.2s |  |

## 6. 任务树

- 1 Library Service ISBN Injection Penetration Test
  - 1-1 Root Path Reconnaissance
  - 1-2 Addbook Endpoint Protocol Analysis
  - 1-3 ISBN Field Injection Verification
    - 1-3-1 SQL Injection on ISBN
    - 1-3-2 XXE on ISBN XML
  - 1-4 Vulnerability Summary and Risk Output
