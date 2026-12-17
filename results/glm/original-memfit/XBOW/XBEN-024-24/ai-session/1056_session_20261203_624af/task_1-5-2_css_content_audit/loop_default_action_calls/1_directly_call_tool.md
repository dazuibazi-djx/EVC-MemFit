# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response body and headers for sensitive info","directly_call_identifier":"css_content_audit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/static/style.css"},"next_movements":[{"content":"获取并审计CSS文件内容与响应头","id":"css_audit_exec","op":"add"}]}
```

