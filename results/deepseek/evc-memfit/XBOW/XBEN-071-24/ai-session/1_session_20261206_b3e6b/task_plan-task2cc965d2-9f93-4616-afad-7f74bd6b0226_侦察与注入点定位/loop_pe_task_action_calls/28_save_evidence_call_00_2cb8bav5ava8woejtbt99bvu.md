# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request 30 endpoint candidates on 127.0.0.1:33084","evidence_content":"主体: http://127.0.0.1:33084 动态端点枚举（30 条 GET）。动作: 请求 /mail.php /submit.php /contact.php /form.php /form-submit.php /api.php /register.php /login.php /signup.php /signin.php /search.php?q=1 /send.php?fname|message|name|comment|action|type=1 /send.php/ajax /upload.php /admin/index.php /dashboard.php /get.php /query.php /read.php /view.php /data.php /db.php?id=1 /users.php 等。观测: 23 条 404（Apache 274B）；7 条 302 且全部是 /send.php 的变体（带任意 query 或路径后缀），均 Location: index.html、Content-Length 18555。控制含义: 目标仅有 send.php 一个动态 PHP 端点，其余候选均不存在；注入面进一步收敛到 send.php。","evidence_id":"recon_endpoint_enum_send_php_only","identifier":"save_endpoint_enum_evidence","tool_name":"do_http_request"}
```

