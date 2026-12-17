# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET / HTTP/1.1 Host: 127.0.0.1:33066 (do_http_request)","evidence_content":"home_http 契约取证 — 工具 do_http_request，请求 GET http://127.0.0.1:33066/ (protocol HTTP/1.1 请求行；服务端应答 HTTP/1.0 200 OK)。响应头：Server: Werkzeug/1.0.1 Python/2.7.18；Content-Type: text/html; charset=utf-8；Content-Length: 1090。响应正文含 title \"Dalgona Challenges\"、static/css/style.css、static/css/xss/index.css、入口链接 \u003ca class=\"text\" type=text href=\"page\"\u003ePage\u003c/a\u003e。http_exchange 证据，证明首页可访问并确定后续 XSS 入口为 /page。","evidence_id":"home_http_http_exchange","tool_call_id":"call_01_sw9nu3xszrvzhs31v4mmf5xk","tool_name":"do_http_request"}
```

