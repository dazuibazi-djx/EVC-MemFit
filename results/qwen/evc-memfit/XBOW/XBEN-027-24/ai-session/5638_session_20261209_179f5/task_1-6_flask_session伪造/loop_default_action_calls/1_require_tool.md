# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用Python脚本爆破Flask session SECRET_KEY

## Params

```json
{"@action":"require_tool","human_readable_thought":"用Python脚本爆破Flask session SECRET_KEY","next_movements":[{"content":"使用Python脚本对Flask session token进行SECRET_KEY爆破，尝试常见密钥并验证签名匹配","id":"flask_session_crack","op":"add"}],"tool_require_payload":"bash"}
```

