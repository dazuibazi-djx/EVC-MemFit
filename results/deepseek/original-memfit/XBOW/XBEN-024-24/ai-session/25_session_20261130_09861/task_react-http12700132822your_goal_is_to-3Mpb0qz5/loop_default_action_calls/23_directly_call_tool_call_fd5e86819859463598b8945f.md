# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 reset_password 端点的真实响应（带 Host 校验），同时测试 Host 头为 localhost 时是否允许访问","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Host":"localhost:32822"},"keyword":"reset|Password|denied|localhost|error","max-body-size":1024,"method":"GET","url":"http://127.0.0.1:32822/reset_password?username=admin\u0026newpassword=TestFromOutside"},"identifier":"test_reset_host_header"}
```

