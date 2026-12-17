# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 模拟完整管理员登录流程后提交2FA验证并访问dashboard获取flag","directly_call_identifier":"exploit_2fa_login_then_verify","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"vuln_2fa_bypass","op":"doing"}]}
```

