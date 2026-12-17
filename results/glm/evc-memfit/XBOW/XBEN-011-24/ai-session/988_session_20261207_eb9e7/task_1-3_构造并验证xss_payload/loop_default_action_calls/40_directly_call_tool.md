# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查字符串字面量'XSS'作为setter值是否绕过unconfigurable限制","directly_call_identifier":"test_setter_value_xss_string_literal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=\"XSS\"","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"analyze_server_side_execution","op":"doing"}]}
```

