# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取管理员登录页HTML结构、隐藏字段及响应头，确认2FA相关端点或表单","directly_call_identifier":"admin_login_baseline_analysis","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/admin/login"},"next_movements":[{"content":"分析 /admin/login 页面结构与认证逻辑","id":"admin_login_recon","op":"add"},{"id":"vuln_2fa_bypass","op":"doing"}]}
```

