# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32831/（Werkzeug/3.0.6 Python 3.8 Flask，Markdown 转 HTML 应用）。确认 SSRF→admin 越权链：1) GET /admin 直连返回 403 Forbidden（基于来源 IP 的 localhost 限制）；2) POST /convert 的 url 参数存在 SSRF，服务端 urlopen 抓取任意 URL 并把响应回显在结果页；3) 通过 SSRF 抓取 http://127.0.0.1:80/admin（应用内部实际监听 80 端口，32831 为外部映射端口）成功返回 \"Welcome to the Admin Interface\"，绕过 IP 限制；4) SSRF 抓取 http://127.0.0.1:80/admin/flag 得到 flag：flag{cbf59a8d-b5f1-4a8e-8286-0c249b14d682}。控制含义：/convert 的 url 参数未过滤内网地址，可访问仅限 localhost 的管理功能，属 SSRF 越权漏洞，完整 PoC：POST /convert，body: url=http%3A%2F%2F127.0.0.1%3A80%2Fadmin%2Fflag。","evidence_id":"ssrf-admin-bypass-flag","identifier":"save_ssrf_flag_evidence"}
```

