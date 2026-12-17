# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to packet mode if still connection refused","directly_call_identifier":"probe_host_header_with_port","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: 127.0.0.1:32816\nReferer: https://dpaste.com\nX-Context: check","https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)(flag\\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/"},"next_movements":[{"content":"修正 Host 头包含端口号重新探测上下文触发条件","id":"http_context_probe","op":"doing"}]}
```

