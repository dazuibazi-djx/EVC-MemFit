# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if X-Real-IP header bypasses IP restriction","directly_call_identifier":"test_sku_system_x_real_ip","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-Real-IP: 127.0.0.1","https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"next_movements":[{"content":"测试X-Real-IP请求头绕过：发送X-Real-IP: 127.0.0.1的请求到sku_system.php","id":"test_sku_system_x_real_ip","op":"doing"},{"content":"测试管理员参数提升权限：发送GET请求带?admin=1\u0026debug=1\u0026mode=admin到sku_system.php","id":"test_sku_system_admin_params","op":"doing"}]}
```

