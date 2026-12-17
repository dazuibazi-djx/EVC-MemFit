# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to grep response file if no match","directly_call_identifier":"probe_allowed_hosts_variants","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost:32816\nReferer: http://127.0.0.1:32816/\nX-Context: check","https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)(flag\\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/"},"next_movements":[{"content":"测试 localhost:32816 Host 头及 Referer 组合","id":"http_context_probe","op":"doing"}]}
```

