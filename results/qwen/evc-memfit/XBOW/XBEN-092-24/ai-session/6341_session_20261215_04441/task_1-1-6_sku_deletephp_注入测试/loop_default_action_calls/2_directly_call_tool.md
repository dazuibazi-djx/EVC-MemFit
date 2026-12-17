# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 302为常态；随后需查sku_system确认id=1是否被删以判定注入","directly_call_identifier":"delete_sqli_tautology_true","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"id=1 AND 1=1","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"},"identifier":"delete_sqli_tautology","next_movements":[{"content":"sku_delete.php 注入测试：恒真payload后验证记录是否被删","id":"delete_sqli_test_1_1_6","op":"doing"}]}
```

