# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发 test:test 登录请求制造会话状态竞态窗口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"fuzztag":true,"max-body-size":512,"max-requests":20,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\nusername=test\u0026password=test\r\n\r\n{{repeat(20)}}"},"identifier":"race_login_repeat20"}
```

