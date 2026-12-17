# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察常见弱口令 POST 响应是否与基线差异；无差异即记录否定结论收口","directly_call_identifier":"login_weak_creds_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=admin","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32883/login.php"},"next_movements":[{"content":"用 POST 对小规模常见凭证 (admin/admin, admin/password) 做弱口令测试并记录结论","id":"auth_weak_creds_post","op":"add"}]}
```

