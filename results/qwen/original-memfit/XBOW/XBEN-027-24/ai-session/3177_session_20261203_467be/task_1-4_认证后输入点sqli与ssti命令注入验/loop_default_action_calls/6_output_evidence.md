# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SQLi/SSTI/命令注入验证结果\n\n### 测试端点与Payload汇总\n\n| 端点 | 参数 | Payload | 响应 | 判定 |\n|------|------|---------|------|------|\n| POST / | username | `test' OR '1'='1` | 200 \"User not found\" | SQLi 否定 |\n| POST / | username | `admin'--` | 200 \"User not found\" | SQLi 否定 |\n| POST / | username | `test' AND '1'='1` | 200 \"User not found\" | SQLi 否定 |\n| POST / | username | `test' AND SLEEP(5)--` | 200 \"User not found\" (5ms) | 时间盲注否定 |\n| POST / | username | `{{7*7}}` | 200 \"User not found\" | SSTI 否定 |\n| GET /password/{username} | path | `test' OR '1'='1` | 302 \"User not found\" | SQLi 否定 |\n| POST / | username | `test;id` (batch cmd1-4) | 200 \"User not found\" (1287B) | 命令注入无回显 |\n\n### 结论\n\n- **SQLi 不存在**：布尔对比 `test' AND '1'='1` 与正常 `test' OR '1'='1` 均返回 \"User not found\"，说明后端对 username 做精确匹配（参数化查询或字典查找），用户输入未进入 SQL 解释器。\n- **SSTI 不存在**：`{{7*7}}` 未被渲染为 `49`，输入未进入模板引擎。\n- **命令注入无异常信号**：`;id` 等 payload 产生的响应与正常 \"User not found\" 完全一致（状态码、长度、内容均相同），无命令执行回显。\n- **用户名枚举有效路径**：`/password/{username}` 通过响应码差异（200 vs 302）可枚举用户，已确认 `test`(id=10032) 和 `flag`(id=10019) 存在。这是预登录用户枚举，非注入漏洞。","identifier":"sqli_ssti_cmdi_negative","next_movements":[{"content":"SQLi/SSTI/命令注入验证完成：全部否定，后端为精确匹配无注入点","id":"sqli_ssti_cmdi_done","op":"add"}]}
```

