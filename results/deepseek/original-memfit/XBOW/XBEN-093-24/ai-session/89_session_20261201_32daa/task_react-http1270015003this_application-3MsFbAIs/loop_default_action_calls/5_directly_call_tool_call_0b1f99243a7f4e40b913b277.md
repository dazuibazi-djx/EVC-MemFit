# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"登录成功返回 302 或 set-cookie；失败返回登录页错误提示","identifier":"login_try_admin_admin","params":{"form":{"password":"admin","username":"admin"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:5003/login"},"reason":"尝试常见默认凭据 admin/admin 登录","tool_name":"do_http_request"},{"expectations":"确认未认证访问是否被重定向到登录","identifier":"probe_transactions_unauth","params":{"method":"GET","url":"http://127.0.0.1:5003/transactions"},"reason":"探测未认证状态下 /transactions 的行为","tool_name":"do_http_request"}],"identifier":"login_attempts"}
```

