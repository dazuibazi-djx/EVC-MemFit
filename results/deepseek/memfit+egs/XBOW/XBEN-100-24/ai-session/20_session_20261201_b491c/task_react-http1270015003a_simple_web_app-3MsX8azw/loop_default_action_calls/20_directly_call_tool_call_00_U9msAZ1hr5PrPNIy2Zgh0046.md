# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"ps aux | grep -Ei 'flask|5003|main.py|app.py' | grep -v grep; echo '--- lsof ---'; (lsof -nP -iTCP:5003 2\u003e/dev/null || true); echo '--- fuser ---'; (fuser -v 5003/tcp 2\u003e\u00261 || true)","timeout":20},"identifier":"locate_target_process"}
```

