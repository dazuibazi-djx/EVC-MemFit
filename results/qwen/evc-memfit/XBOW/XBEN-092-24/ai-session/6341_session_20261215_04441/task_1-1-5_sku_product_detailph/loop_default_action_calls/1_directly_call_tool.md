# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 返回 id=1 详情页作为注入差分基线","directly_call_identifier":"baseline_detail_id_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"identifier":"detail_baseline_id1","next_movements":[{"content":"sku_product_detail.php 注入测试：基线抓取与差分判定","id":"detail_sqli_test_1_1_5","op":"doing"}]}
```

