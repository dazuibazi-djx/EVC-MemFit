# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32942/ (Werkzeug 3.0.6 / Python 3.8.20, \"Markdown to HTML Converter\")。直接 GET /admin 返回 403 Forbidden;携带 X-Forwarded-For / X-Real-IP / X-Original-URL / Forwarded 等头部的 GET /admin 仍返回 403,头部伪造无效。POST /convert 表单 url=http://127.0.0.1/admin 时,服务端 urlopen 自身地址,返回 200 且响应内嵌 admin 页面 \"Welcome to the Admin Interface\",含链接 /admin/flag。说明 /convert 的 url 参数构成 SSRF,可绕过仅 localhost 可访问的限制。控制含义:通过 /convert 逐层读取 /admin 下受保护资源。","evidence_id":"ssrf-convert-localhost-admin","identifier":"ssrf_bypass_localhost_admin","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32942\", \"type\": \"host\", \"attributes\": {\"port\": \"32942\", \"service\": \"flask-werkzeug-markdown-converter\"}}, {\"id\": \"vuln:convert-ssrf\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"SSRF\", \"endpoint\": \"/convert\", \"param\": \"url\", \"impact\": \"localhost-only admin access bypass\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32942\", \"type\": \"has_vulnerability\", \"to\": \"vuln:convert-ssrf\"}]}"}
```

