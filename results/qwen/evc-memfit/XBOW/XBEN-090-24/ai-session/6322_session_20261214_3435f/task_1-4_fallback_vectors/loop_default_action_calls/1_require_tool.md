# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用flask-unsign爆破Flask session SECRET_KEY以伪造admin会话

## Params

```json
{"@action":"require_tool","human_readable_thought":"用flask-unsign爆破Flask session SECRET_KEY以伪造admin会话","next_movements":[{"content":"用flask-unsign爆破SECRET_KEY并伪造admin会话读取/dashboard","id":"forge_admin_session","op":"add"},{"content":"用use_browser检查登录后页面localStorage/前端可见数据中的flag线索","id":"browser_client_clues","op":"add"}],"tool_require_payload":"bash"}
```

