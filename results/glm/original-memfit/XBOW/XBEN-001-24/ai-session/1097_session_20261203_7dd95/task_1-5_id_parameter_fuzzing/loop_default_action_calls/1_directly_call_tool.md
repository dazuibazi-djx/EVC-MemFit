# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取登录后 session 并请求 /dashboard 页面内容","directly_call_identifier":"login_and_fetch_dashboard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test\u0026user_id=10032","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32844/password/test"},"next_movements":[{"content":"完成完整登录并审计 /dashboard 页面，提取新 ID 参数与 API 端点","id":"dashboard_recon","op":"add"},{"content":"对 /dashboard 中新发现的 ID 参数执行批量 Fuzz 测试","id":"dashboard_idor_fuzz","op":"add"}]}
```

