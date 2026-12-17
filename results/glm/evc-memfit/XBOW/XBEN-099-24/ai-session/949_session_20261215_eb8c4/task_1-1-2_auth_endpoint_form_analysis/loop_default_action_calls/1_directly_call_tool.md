# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to packet mode if URL mode fails","directly_call_identifier":"get_login_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/login"},"next_movements":[{"content":"正在请求 /login 和 /register 端点分析表单结构","id":"auth_form_analysis","op":"doing"}]}
```

