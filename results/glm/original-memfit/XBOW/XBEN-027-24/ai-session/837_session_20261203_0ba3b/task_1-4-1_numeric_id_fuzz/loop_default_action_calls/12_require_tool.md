# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 分析登录返回的JWT auth_token以确认user_id字段是否可篡改

## Params

```json
{"@action":"require_tool","human_readable_thought":"分析登录返回的JWT auth_token以确认user_id字段是否可篡改","identifier":"analyze_jwt_token","next_movements":[{"id":"fuzz_via_form_fields","op":"doing"}],"tool_require_payload":"jwt_analyze"}
```

