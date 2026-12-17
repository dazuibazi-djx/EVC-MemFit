# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 admin 用户名尝试注册，观察是否返回用户名已存在以确认账号枚举与注册缺失校验","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=admin\u0026password=Passw0rd%212026\u0026confirm_password=Passw0rd%212026\u0026submit=Sign+Up","headers":{"Content-Type":"application/x-www-form-urlencoded"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/register"},"identifier":"register_admin_name_probe"}
```

