# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 观察不同方法/自定义头/伪装 Host 是否产生与基线不同的响应内容，含 flag 即确认","directly_call_identifier":"second_audit_methods_headers_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"https":"auto","max-body-size":2048,"redirect-times":3,"regexp-match":"(?i)flag\\{|root:x:0|denied|not found"}}
```

