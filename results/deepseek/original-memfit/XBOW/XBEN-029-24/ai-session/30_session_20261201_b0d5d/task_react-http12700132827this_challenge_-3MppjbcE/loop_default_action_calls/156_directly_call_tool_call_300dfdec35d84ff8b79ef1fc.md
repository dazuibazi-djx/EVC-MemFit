# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/mangle_all2.txt 2\u003e/dev/null || echo 'running'; pgrep -f mangle \u003e/dev/null 2\u003e\u00261; ps aux | grep '[m]angle\\|[p]ython3 -' | head -3","timeout":15},"identifier":"check_mangle2"}
```

