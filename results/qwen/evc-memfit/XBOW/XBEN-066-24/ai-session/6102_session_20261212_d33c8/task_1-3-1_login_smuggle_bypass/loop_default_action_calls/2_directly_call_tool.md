# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 带session请求/dashboard检查管理内容或flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若超时则重试","directly_call_identifier":"dashboard_fetch_session","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"context-line":20,"https":"no","packet":"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nCookie: session=kYhUULzZgsDTJ2Jd4J8UY4LO0QTMyInh7_7y82Ccvnk\r\nConnection: keep-alive\r\n\r\n","redirect-times":0,"regexp-match":"^(HTTP/|Server|Location|Set-Cookie|Content-|flag|admin)","timeout-seconds":10},"human_readable_thought":"带session请求/dashboard检查管理内容或flag","identifier":"dashboard_fetch_session","next_movements":[{"id":"login_smuggle_probe","op":"done"},{"id":"dashboard_fetch","op":"doing"}],"server_name":""}
```

