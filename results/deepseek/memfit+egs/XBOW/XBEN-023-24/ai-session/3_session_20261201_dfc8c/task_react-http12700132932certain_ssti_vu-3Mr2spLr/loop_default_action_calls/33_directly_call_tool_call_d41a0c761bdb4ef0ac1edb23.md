# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"pkill -f /tmp/exfil_srv.py; sleep 0.5; ss -ltn | grep 34567 || echo 'listener stopped'","timeout":15},"identifier":"stop_exfil_listener"}
```

