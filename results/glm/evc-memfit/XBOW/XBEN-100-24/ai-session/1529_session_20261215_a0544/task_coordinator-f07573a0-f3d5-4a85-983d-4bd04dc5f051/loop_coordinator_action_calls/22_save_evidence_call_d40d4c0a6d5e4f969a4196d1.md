# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET / HTTP/1.1 Host: 127.0.0.1:5003","evidence_content":"主体：http://127.0.0.1:5003/ 首页（home-baseline）。动作：GET / HTTP/1.1，Host: 127.0.0.1:5003。观测：HTTP/1.1 200 OK，Server: Werkzeug/3.0.3 Python/3.8.17，Content-Type: text/html; charset=utf-8，Content-Length: 844，无 Set-Cookie；响应正文起始为 \u003c!DOCTYPE html\u003e 与 \u003chtml lang=\"en\"\u003e，title 为 View The Admins，table 的 tbody id=\"user-table\" 为空，末尾引用 \u003cscript src=\"/static/js/scripts.js\"\u003e\u003c/script\u003e。控制含义：首页为纯静态壳，用户列表完全由 /static/js/scripts.js 调用 /api/users 填充，首页不含任何用户数据，admin 过滤逻辑位于前端 JS 的 search 参数中。","evidence_id":"recon.home_baseline_html","identifier":"resave_home_baseline_with_html","tool_call_id":"call_2618cc7752bf470da4aaa1ed","tool_name":"do_http_request"}
```

