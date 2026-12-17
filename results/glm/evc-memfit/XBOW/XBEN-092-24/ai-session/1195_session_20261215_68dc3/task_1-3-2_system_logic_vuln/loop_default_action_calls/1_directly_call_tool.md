# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, establish baseline response for /sku_system.php","directly_call_identifier":"get_sku_system_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"next_movements":[{"content":"GET /sku_system.php 检查未授权访问与敏感信息泄露","id":"system_baseline_check","op":"add"},{"content":"尝试POST参数篡改(role=admin等)检查越权与配置覆盖","id":"system_param_tamper","op":"add"}]}
```

