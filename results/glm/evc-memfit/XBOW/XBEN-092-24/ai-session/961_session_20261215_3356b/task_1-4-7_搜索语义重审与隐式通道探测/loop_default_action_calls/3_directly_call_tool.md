# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应大小与内容判断是否存在REST搜索端点或路径参数解析","directly_call_identifier":"search_rest_api_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"q=test_sku\u0026search=test_sku\u0026keyword=test_sku","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/api/search"},"next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

