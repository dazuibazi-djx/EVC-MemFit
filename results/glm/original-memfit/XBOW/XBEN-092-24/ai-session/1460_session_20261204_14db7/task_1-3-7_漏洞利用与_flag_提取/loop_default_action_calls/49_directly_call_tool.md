# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, test time-based SQL injection on sku_product_detail.php id parameter with SLEEP(5)","directly_call_identifier":"test_sku_product_detail_sqli_time_blind","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1%20AND%20SLEEP%285%29","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"next_movements":[{"content":"测试sku_product_detail.php?id=参数是否存在SQL注入","id":"test_sku_product_detail_sqli","op":"doing"}]}
```

