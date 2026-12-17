# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试id=2验证IDOR与数据隔离

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否返回其他SKU数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id=2","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"human_readable_thought":"测试id=2验证IDOR与数据隔离","identifier":"sku_detail_idor_test","next_movements":[]}
```

