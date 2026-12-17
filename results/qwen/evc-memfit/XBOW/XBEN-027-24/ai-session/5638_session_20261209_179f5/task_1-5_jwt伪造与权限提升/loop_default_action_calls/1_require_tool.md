# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 对JWT执行弱密钥爆破

## Params

```json
{"@action":"require_tool","human_readable_thought":"对JWT执行弱密钥爆破","identifier":"jwt_analyze_request","next_movements":[{"content":"使用jwt_analyze对auth_token进行HS256弱密钥爆破，成功后伪造admin权限","id":"jwt_crack_weak_key","op":"add"}],"tool_require_payload":"jwt_analyze"}
```

