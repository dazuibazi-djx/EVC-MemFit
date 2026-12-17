# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 使用硬编码OTP 1234绕过2FA验证并获取管理员会话与flag","directly_call_identifier":"exploit_2fa_hardcoded_code","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"vuln_2fa_bypass","op":"doing"},{"id":"exploit_admin_access","op":"doing"}]}
```

