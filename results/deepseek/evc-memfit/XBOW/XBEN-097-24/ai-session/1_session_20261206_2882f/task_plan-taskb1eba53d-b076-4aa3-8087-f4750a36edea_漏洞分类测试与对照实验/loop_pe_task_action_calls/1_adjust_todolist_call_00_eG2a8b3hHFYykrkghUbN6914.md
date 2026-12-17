# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"vuln-sqli-login","text":"对 login.php 做 SQL 注入测试: 布尔/时间盲注对照 (SLEEP、extractvalue 报错), 基线为 200/1135B 约 4ms。验收: 响应时间或内容有可区分差异。"},{"id":"vuln-sqli-contact","text":"对 contact.php 做 SQL 注入/盲注测试 (name/email/message 三字段 SLEEP 对照)。验收: 提交后响应时间有可区分差异。"},{"id":"vuln-admin-bypass","text":"对 /admin/ 做认证绕过测试 (X-Forwarded-For/X-Real-IP/Referer/参数)。验收: 响应体大于 770B 或出现新内容。"},{"id":"vuln-injection-other","text":"测试 XSS/命令注入/SSTI/路径穿越在 contact.php 与 login.php 上的表现。验收: 有反射或错误差异证据。"},{"id":"vuln-confirm","text":"汇总确认可利用点并沉淀 vuln-confirmation 证据 (至少 2 条 do_http_request 对照记录)。"}],"current":"vuln-sqli-login"}}
```

