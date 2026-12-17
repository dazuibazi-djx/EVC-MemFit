# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，Content-Type: application/json。动作: body {\"fullname\":\u003cp\u003e,\"email\":\"a@a.a\",\"phone\":\"1\",\"subject\":\"s\"}，p 取 a / a' / a' AND '1'='1 / a' AND '1'='2 / a\\ / a\" 共 6 变体，顺序发送。观测: 6 包全部 302 Found，Content-Length 18555，时长 4-7ms，完全一致。控制含义: send.php 不解析 JSON body（仅处理 x-www-form-urlencoded），JSON 形态下所有字段为空，注入面无法通过 JSON 触达。","evidence_id":"injection_probe_send_php_json","identifier":"save_json_probe_evidence","tool_name":"do_http_request"}
```

