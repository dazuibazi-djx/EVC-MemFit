# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发 20 个 admin_panel 请求观察竞态窗口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"fuzztag":true,"headers":{"Cookie":"session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk"},"keyword":"flag","max-body-size":2048,"max-requests":20,"packet":"GET /admin_panel HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\n\r\n","regexp-match":"flag|Flag|FLAG"},"identifier":"race_admin_panel_20"}
```

