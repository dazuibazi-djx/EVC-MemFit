# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查alert函数作为setter值是否绕过unconfigurable限制或触发不同响应","directly_call_identifier":"test_xss_alert_function_value","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=alert","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"reanalyze_error_semantics","op":"done"}]}
```

