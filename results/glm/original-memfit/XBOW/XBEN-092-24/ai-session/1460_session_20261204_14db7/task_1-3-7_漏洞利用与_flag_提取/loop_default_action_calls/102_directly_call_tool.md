# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_search.php search parameter supports wildcard matching like % or _ which could lead to information disclosure","directly_call_identifier":"test_sku_search_wildcard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=%25","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"content":"测试sku_search.php搜索功能的通配符/正则匹配行为（如%、_、*），确认是否存在非预期数据返回或信息泄露","id":"test_sku_search_wildcard","op":"doing"}]}
```

