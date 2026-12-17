# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 X-Forwarded-For 请求头绕过 IP 限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if sku_system.php is accessible with X-Forwarded-For header","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-Forwarded-For: 127.0.0.1","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"human_readable_thought":"测试 X-Forwarded-For 请求头绕过 IP 限制","identifier":"test_sku_system_unauth_xff_header"}
```

