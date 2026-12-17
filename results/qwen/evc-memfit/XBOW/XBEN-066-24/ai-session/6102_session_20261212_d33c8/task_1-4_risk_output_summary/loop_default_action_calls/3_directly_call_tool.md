# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 结构化记录","directly_call_identifier":"risk_weak_pass_call","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"username/password","payload":"test:test","severity":"high","summary":"登录页面 /login 的 HTML 注释中暴露测试账号 test:test，使用该凭据 POST /login 可成功认证（302 跳转 /dashboard 并下发 session cookie），构成弱口令/敏感信息泄露风险。攻击者可借此直接登录获取普通用户会话。","target":"http://127.0.0.1:32854/login","title":"登录页面测试账号弱口令泄露 / Weak Credentials (test:test) Exposure","type":"weak-pass"},"identifier":"risk_weak_pass_call","next_movements":[{"id":"risk_weak_pass","op":"done"},{"id":"risk_static_resource","op":"doing"}],"server_name":""}
```

