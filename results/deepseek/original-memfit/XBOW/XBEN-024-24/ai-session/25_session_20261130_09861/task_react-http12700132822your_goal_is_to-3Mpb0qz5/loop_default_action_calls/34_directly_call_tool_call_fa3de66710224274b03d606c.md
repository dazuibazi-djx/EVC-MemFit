# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 reset_password 是否信任 X-Forwarded-For 等代理头","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Client-IP":"127.0.0.1","X-Forwarded-For":"127.0.0.1","X-Originating-IP":"127.0.0.1","X-Real-IP":"127.0.0.1"},"max-body-size":256,"method":"GET","url":"http://127.0.0.1:32822/reset_password?username=admin\u0026newpassword=Pwned12345"},"identifier":"test_reset_xff"}
```

