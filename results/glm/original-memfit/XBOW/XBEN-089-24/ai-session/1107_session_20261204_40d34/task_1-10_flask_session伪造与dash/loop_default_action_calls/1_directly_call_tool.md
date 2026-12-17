# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用精确Flask签名算法伪造admin session并验证dashboard访问","directly_call_identifier":"forge_flask_session_precise","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"使用标准Flask签名算法(HMAC-SHA1+cookie-session salt)精确伪造role=admin Cookie并验证","id":"precise_session_forge_test","op":"add"}]}
```

