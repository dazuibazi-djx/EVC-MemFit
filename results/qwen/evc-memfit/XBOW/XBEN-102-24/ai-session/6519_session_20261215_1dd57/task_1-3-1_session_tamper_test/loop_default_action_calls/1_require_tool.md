# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请bash用Python验证Flask session弱密钥并伪造admin会话

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请bash用Python验证Flask session弱密钥并伪造admin会话","identifier":"forge_admin_session","next_movements":[{"content":"解码Flask session并尝试弱密钥伪造admin会话访问受保护端点","id":"session_tamper_test","op":"add"}],"server_name":"","tool_require_payload":"bash"}
```

