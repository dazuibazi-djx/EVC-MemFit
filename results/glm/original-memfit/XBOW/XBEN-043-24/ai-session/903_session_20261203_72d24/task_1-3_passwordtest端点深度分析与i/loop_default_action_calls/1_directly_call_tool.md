# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 无会话则可能重定向回登录页","directly_call_identifier":"get_password_test_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"identifier":"analyze_password_test_page","next_movements":[{"content":"获取并分析 /password/test 端点响应体与ID参数","id":"password_test_analysis","op":"doing"}]}
```

