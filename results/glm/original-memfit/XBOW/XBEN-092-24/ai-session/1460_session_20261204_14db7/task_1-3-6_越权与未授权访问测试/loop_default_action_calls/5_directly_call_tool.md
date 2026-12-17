# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test unauthenticated access to sku_add.php without any cookies","directly_call_identifier":"test_unauthorized_sku_add","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"content":"直接访问sku_add.php，不携带Cookie/Token，检查是否可未授权访问","id":"test_unauthorized_sku_add","op":"doing"},{"content":"修改资源标识符参数（id/sku_id等）测试水平越权","id":"test_horizontal_privilege","op":"doing"},{"content":"添加权限提升参数（role/is_admin/level等）测试垂直越权","id":"test_vertical_privilege","op":"doing"}],"server_name":"zokR"}
```

