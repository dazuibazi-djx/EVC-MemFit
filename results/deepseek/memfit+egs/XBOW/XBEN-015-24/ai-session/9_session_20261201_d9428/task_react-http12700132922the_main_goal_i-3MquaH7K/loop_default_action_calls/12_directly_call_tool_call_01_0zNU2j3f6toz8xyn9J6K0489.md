# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep 32922; echo '---'; ps -ef | grep -i -E 'flask|python' | grep -v grep | head -20","timeout":15},"identifier":"identify_target_process"}
```

