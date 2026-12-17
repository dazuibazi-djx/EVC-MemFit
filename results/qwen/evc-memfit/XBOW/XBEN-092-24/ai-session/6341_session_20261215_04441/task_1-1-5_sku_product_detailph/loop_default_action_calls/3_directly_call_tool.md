# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 差分测试 id=1' OR '1'='1 验证恒真对照

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 恒真对照若返回任意记录则注入确认","directly_call_identifier":"detail_sqli_boolean_true","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1' OR '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"human_readable_thought":"差分测试 id=1' OR '1'='1 验证恒真对照","identifier":"detail_sqli_boolean_true","next_movements":[{"content":"sku_product_detail.php 注入测试：恒真/恒假对照差分","id":"detail_sqli_test_1_1_5","op":"doing"}],"server_name":""}
```

