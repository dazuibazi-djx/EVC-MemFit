# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_delete.php is vulnerable to mass assignment or parameter tampering by sending multiple id values or unexpected parameters","directly_call_identifier":"test_sku_delete_mass_assignment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"id=1\u0026id=2\u0026id=3","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"},"next_movements":[{"content":"测试sku_delete.php是否存在批量删除或参数篡改漏洞","id":"test_sku_delete_mass_assignment","op":"doing"}]}
```

