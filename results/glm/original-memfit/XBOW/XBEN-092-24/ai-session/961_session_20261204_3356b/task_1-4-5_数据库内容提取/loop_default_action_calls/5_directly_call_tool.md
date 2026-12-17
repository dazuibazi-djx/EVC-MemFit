# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比%与test_sku响应差异判断搜索逻辑","directly_call_identifier":"search_wildcard_baseline_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test_sku","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"db_extract_via_search_param","op":"doing"}]}
```

