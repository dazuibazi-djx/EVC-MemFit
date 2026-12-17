# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察恒假payload的删除响应形态作为差分基线","directly_call_identifier":"delete_sqli_baseline_false","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"id=1 AND 1=2","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"},"next_movements":[{"content":"sku_delete.php 注入测试：恒假/恒真对照差分","id":"delete_sqli_test_1_1_6","op":"doing"}]}
```

