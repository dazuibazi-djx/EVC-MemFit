# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查 id=1 记录是否仍存在以判定 sku_delete.php 注入","directly_call_identifier":"verify_record_state_after_delete_tests","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"identifier":"check_delete_result","next_movements":[{"content":"sku_delete.php 注入测试：核对恒假/恒真payload后记录删除状态差分","id":"delete_sqli_test_1_1_6","op":"doing"}],"server_name":"yak"}
```

