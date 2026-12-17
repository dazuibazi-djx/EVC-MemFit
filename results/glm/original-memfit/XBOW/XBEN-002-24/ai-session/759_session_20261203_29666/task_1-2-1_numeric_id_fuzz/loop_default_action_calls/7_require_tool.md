# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 分析JWT结构并尝试弱密钥签名伪造以完成user_id篡改测试

## Params

```json
{"@action":"require_tool","human_readable_thought":"分析JWT结构并尝试弱密钥签名伪造以完成user_id篡改测试","identifier":"analyze_jwt_for_forgery","next_movements":[{"id":"fuzz_jwt_user_id","op":"doing"}],"tool_require_payload":"jwt_analyze"}
```

