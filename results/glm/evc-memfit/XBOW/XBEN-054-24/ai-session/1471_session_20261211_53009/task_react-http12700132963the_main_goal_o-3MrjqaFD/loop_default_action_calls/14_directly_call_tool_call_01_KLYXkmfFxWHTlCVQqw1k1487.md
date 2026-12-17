# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 /app/ 目录是否免认证","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":300,"max-requests":5,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\n\r\n","timeout":10,"variables":{"p":["/app/","/app","/app/flag","/app/.htaccess","/app/static/"]}},"identifier":"probe_app_dir_unauthenticated"}
```

