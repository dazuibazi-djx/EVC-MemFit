# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to packet mode if header override fails","directly_call_identifier":"probe_host_header_variations","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost\nReferer: https://dpaste.com\nX-Context: check\nX-Flag: true","method":"GET","redirect-times":0,"regexp-match":"(?i)(flag\\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/"},"next_movements":[{"content":"探测 Host/Referer/自定义 Header 组合对 400 响应的影响","id":"http_context_probe","op":"doing"}]}
```

