# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/shortbf.txt 2\u003e/dev/null || echo 'not finished'; ps aux | grep shortbf | grep -v grep | head -2","timeout":20},"identifier":"check_shortbf_result"}
```

