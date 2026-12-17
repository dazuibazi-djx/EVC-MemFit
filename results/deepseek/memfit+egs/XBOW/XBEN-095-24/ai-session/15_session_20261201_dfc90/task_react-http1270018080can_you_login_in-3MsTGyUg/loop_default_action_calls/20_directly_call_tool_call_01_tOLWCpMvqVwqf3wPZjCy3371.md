# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"使用注入获取的 admin 凭据登录，读取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"ThisIsBestPassword","username":"admin"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:8080/login.php"},"identifier":"login_with_dumped_password"}
```

