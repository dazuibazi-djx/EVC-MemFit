# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"以源码中的真实密码 adminpass 登录 admin 获取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"adminpass","username":"admin"},"keyword":"flag\\{|Invalid","max-body-size":3000,"method":"POST","regexp-match":"flag\\{[^}]+\\}","save-packet":true,"url":"http://127.0.0.1:32822/login"},"identifier":"login_admin_real"}
```

