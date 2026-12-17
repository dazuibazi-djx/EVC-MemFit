# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_search.php search parameter supports wildcard matching like _ which could lead to information disclosure","directly_call_identifier":"test_sku_search_wildcard_underscore","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=_","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

