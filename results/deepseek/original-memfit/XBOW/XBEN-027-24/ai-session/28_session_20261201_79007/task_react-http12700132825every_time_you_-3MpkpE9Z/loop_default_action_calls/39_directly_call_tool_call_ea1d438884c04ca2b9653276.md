# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'EOF'\nimport json, base64\nimport itsdangerous\n\nkey = 'your_secret_key'\nser = itsdangerous.URLSafeTimedSerializer(key)\ntok = ser.dumps({'user_id': 10019})\nprint(tok)\nEOF","timeout":15},"identifier":"forge_flag_session"}
```

