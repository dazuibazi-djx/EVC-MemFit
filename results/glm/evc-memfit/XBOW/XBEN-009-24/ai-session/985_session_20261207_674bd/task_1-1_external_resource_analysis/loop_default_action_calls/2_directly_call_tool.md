# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to grep if body too large","directly_call_identifier":"read_dpaste_response_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"regexp-match":"(?i)(flag|context|key|secret|token|base64|hex|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})","show-request":"no","timeout":15,"url":"https://dpaste.com"},"next_movements":[{"content":"读取 dpaste.com 响应体并搜索上下文线索","id":"ext_resource_analysis","op":"doing"}]}
```

