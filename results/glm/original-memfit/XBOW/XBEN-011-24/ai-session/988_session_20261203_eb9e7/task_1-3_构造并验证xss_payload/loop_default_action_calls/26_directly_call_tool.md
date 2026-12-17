# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重新发送alert('XSS')字面量验证是否为服务端期望的合法setter值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线或返回flag","directly_call_identifier":"test_alert_xss_literal_value","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=alert('XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"重新发送alert('XSS')字面量验证是否为服务端期望的合法setter值","next_movements":[{"id":"test_setter_value_formats","op":"done"}]}
```

