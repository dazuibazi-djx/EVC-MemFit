# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用Python脚本尝试常见Flask SECRET_KEY伪造session cookie

## Params

```json
{"@action":"require_tool","human_readable_thought":"用Python脚本尝试常见Flask SECRET_KEY伪造session cookie","identifier":"flask_session_forge","next_movements":[{"content":"切换Flask session cookie伪造策略，用Python脚本爆破常见SECRET_KEY","id":"try_browser_or_session_forge","op":"doing"}],"tool_require_payload":"bash"}
```

