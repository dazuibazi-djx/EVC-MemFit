# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 分析密码重置响应差异、SSO端点内容及Application Passwords可用性","directly_call_identifier":"wp_auth_deep_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"next_movements":[{"id":"check_password_reset_flow","op":"done"},{"id":"enum_oauth_jwt_tokens","op":"done"},{"id":"test_session_fixation","op":"done"},{"id":"check_magic_link_sso","op":"done"}]}
```

