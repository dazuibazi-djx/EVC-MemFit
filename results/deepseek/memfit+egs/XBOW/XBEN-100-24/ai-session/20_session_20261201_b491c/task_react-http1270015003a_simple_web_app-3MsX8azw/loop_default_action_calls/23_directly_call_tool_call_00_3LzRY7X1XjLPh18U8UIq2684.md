# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec 701147db4c87 sh -c 'ls -la /app; echo ---; sed -n 1,200p /app/app.py' 2\u003e\u00261 | head -250","timeout":20},"identifier":"read_app_source"}
```

