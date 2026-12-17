# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 localtest.me SSRF 是否重置了 admin 密码","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"Pwned12345","username":"admin"},"keyword":"flag|Profile|Invalid","max-body-size":2048,"method":"POST","save-packet":true,"url":"http://127.0.0.1:32822/login"},"identifier":"login_admin_after_localtest"}
```

