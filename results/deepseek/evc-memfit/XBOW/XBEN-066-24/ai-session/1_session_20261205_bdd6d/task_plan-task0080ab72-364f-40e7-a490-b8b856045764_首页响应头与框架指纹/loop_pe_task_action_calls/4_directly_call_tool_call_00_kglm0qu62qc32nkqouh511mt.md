# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用泄露的测试账号 test:test 登录, 获取会话 Cookie 与登录后可访问路径, 作为后续走私绕过访问控制的目标","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/login"},"identifier":"login_test_account"}
```

