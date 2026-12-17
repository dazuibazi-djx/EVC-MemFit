# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/sku_search.php的GET参数、路径参数及REST端点变体

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应大小与内容判断是否存在隐式搜索通道","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"search=test_sku\u0026q=test_sku\u0026keyword=test_sku","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"测试/sku_search.php的GET参数、路径参数及REST端点变体","identifier":"search_semantics_retest","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

