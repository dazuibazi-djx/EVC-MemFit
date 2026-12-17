# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_product_detail.php id parameter is numeric and vulnerable to boolean blind SQL injection by sending id=1 AND 1=1 vs id=1 AND 1=2","directly_call_identifier":"test_sku_product_detail_sqli_numeric_bool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id=1%20AND%201%3D2","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"next_movements":[{"id":"test_sku_product_detail_sqli","op":"doing"}]}
```

