# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"sleep 45; pgrep -f crack.py \u003e/dev/null \u0026\u0026 echo RUNNING || echo DONE; cat /tmp/crack_result.log","timeout":60},"identifier":"check_custom_cracker"}
```

