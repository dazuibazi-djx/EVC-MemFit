# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 解码Session Cookie并探测弱密钥。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s timeout, expect decoded payload and potential weak key hits","directly_call_identifier":"decode_and_verify_session_cookie","directly_call_tool_name":"jwt_analyze","directly_call_tool_params":{"check-weak-keys":"yes","token":"eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g"},"human_readable_thought":"解码Session Cookie并探测弱密钥。","identifier":"analyze_session_token_weak_keys","server_name":""}
```

