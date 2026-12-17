# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep -w 5003; echo '---ps---'; ps aux | grep -iE 'flask|5003|python3? ' | grep -v grep | head -20","timeout":20},"identifier":"locate_app_process"}
```

