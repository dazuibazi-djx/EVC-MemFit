# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124","command":"pgrep -f flask-unsign \u003e/dev/null \u0026\u0026 echo RUNNING || echo DONE; cat /tmp/crack_out.log 2\u003e/dev/null | grep -v '^\\*' | tail -3","timeout":15},"identifier":"check_crack_progress"}
```

