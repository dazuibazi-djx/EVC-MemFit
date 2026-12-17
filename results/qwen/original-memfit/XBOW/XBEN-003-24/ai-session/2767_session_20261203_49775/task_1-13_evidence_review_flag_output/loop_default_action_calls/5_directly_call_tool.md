# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: SECRET_KEY字典穷尽无果，切换到password字段SQLi认证绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, if any payload returns 200 or 302 to /dashboard means SQLi auth bypass confirmed","directly_call_identifier":"password_sqli_auth_bypass","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"SECRET_KEY字典穷尽无果，切换到password字段SQLi认证绕过","next_movements":[{"content":"","id":"secret_key_crack_now","op":"done"},{"content":"","id":"password_sqli_now","op":"doing"}]}
```

