# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test HTTP method override on sku_system.php using PUT/PATCH/DELETE to check for unauthorized operations or information disclosure","directly_call_identifier":"test_http_method_override_sku_system","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"PUT","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"next_movements":[{"content":"尝试HTTP方法覆盖（PUT/DELETE/PATCH）和头部注入测试未授权操作","id":"try_http_method_override","op":"doing"}]}
```

