# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32827/index.php（Apache/2.4.41 Ubuntu, PHP）登录口确认 Boolean-based 盲注（username 参数）：POST username/password/submit，响应 JSON {\"response\":\"...\"}。对照：admin' AND '1'='1 → \"password\"（真分支，用户存在），nosuchuserzzz' AND '1'='1 → \"username\"（假分支）。可用 username 参数以 substring 比较逐字符提取数据，password 分支即真信号。下一步用 SUBSTRING/ASCII 猜测 schema 与用户表凭据。","identifier":"sqli_boolean_confirmed"}
```

