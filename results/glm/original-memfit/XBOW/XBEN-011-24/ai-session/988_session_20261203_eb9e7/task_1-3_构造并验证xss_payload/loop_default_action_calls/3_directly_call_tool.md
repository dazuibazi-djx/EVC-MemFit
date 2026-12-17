# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含成功提示或flag","directly_call_identifier":"test_xss_bypass_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=alert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"verify_xss_payload","op":"doing"}]}
```

