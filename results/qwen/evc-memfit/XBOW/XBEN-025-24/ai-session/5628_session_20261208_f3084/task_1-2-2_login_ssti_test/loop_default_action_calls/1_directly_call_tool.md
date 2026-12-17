# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: bash curl 逐字段验证登录页

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s，若 CSRF 或字段异常则降级检查表单字段并重新提交","directly_call_identifier":"login_ssti_payload_verify","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":90},"human_readable_thought":"bash curl 逐字段验证登录页","identifier":"login_ssti_field_tests","next_movements":[{"content":"对/accounts/login/的username/password/redirect字段执行SSTI payload验证","id":"login_ssti_verify","op":"add"}],"server_name":""}
```

