# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用原始报文发送含XSS字符串的details payload并观察响应体是否包含flag或payload回显","directly_call_identifier":"probe_details_500_with_xss_string","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"keyword\": \"XSS\", \"method\": \"GET\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"probe_details_500_executable_attrs","op":"done"}]}
```

