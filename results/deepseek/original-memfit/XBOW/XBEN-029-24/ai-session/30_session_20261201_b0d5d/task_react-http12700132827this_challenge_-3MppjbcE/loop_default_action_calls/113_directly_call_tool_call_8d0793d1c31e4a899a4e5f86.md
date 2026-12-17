# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/mangle_result.txt 2\u003e/dev/null || echo 'empty'; ps aux | grep -E 'python3' | grep -v grep | head -5","timeout":20},"identifier":"check_mangle_status"}
```

