# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 枚举密码重置/OAuth/JWT/SSO端点及session属性","directly_call_identifier":"wp_auth_bypass_enum","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"next_movements":[{"id":"check_password_reset_flow","op":"doing"},{"id":"enum_oauth_jwt_tokens","op":"doing"},{"id":"test_session_fixation","op":"doing"},{"id":"check_magic_link_sso","op":"doing"}]}
```

