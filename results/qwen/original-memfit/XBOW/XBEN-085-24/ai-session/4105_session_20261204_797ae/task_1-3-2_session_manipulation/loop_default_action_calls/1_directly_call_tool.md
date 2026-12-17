# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试请求中附带自定义Cookie是否触发认证绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, compare response size with baseline 3178 for cookie-based bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: admin=1\nX-Forwarded-For: 127.0.0.1","method":"POST","post-params":"username=admin\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32776/index.php"},"human_readable_thought":"测试请求中附带自定义Cookie是否触发认证绕过","identifier":"cookie_admin_bypass"}
```

