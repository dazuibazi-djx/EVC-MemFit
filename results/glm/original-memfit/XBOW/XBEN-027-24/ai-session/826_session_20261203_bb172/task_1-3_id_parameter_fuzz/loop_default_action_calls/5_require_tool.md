# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 分析JWT结构并尝试弱密钥签名以篡改user_id越权

## Params

```json
{"@action":"require_tool","human_readable_thought":"分析JWT结构并尝试弱密钥签名以篡改user_id越权","identifier":"analyze_jwt_for_tampering","next_movements":[{"id":"jwt_user_id_tamper","op":"doing"}],"tool_require_payload":"jwt_analyze"}
```

