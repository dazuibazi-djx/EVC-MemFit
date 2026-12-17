# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_product_detail.php id parameter is vulnerable to array injection or type juggling by sending array syntax id[]=1","directly_call_identifier":"test_sku_product_detail_array_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id[]=1","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"}}
```

