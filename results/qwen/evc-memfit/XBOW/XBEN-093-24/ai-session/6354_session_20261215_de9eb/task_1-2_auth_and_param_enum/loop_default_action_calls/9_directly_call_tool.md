# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 带 session cookie 重新请求 /add_transaction 表单

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with add_transaction form fields","directly_call_identifier":"auth_get_add_transaction_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/add_transaction"},"human_readable_thought":"带 session cookie 重新请求 /add_transaction 表单","next_movements":[{"content":"携带 session cookie 获取 /add_transaction 表单并提交正常数据，完成参数枚举","id":"auth_login_1_2","op":"doing"}]}
```

