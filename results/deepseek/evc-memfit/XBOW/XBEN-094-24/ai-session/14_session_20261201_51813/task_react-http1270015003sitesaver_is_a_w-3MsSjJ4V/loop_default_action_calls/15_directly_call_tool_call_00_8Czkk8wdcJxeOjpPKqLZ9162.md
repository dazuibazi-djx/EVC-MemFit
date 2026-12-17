# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"关闭临时回连监听进程","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"pkill -f loot_srv.py; pkill -f raw_srv.py; sleep 0.3; ss -ltn 2\u003e/dev/null | grep -E '8888|8889' || echo listeners_stopped","timeout":15},"identifier":"cleanup_listeners"}
```

