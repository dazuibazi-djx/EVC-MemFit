# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: user/user 登录成功，携带 session cookie 访问 /transactions 枚举功能表单

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with authenticated content","directly_call_identifier":"auth_fetch_transactions","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/transactions"},"human_readable_thought":"user/user 登录成功，携带 session cookie 访问 /transactions 枚举功能表单","identifier":"authenticated_fetch_transactions"}
```

