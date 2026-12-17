# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for i in 1 2 3 4 5 6; do sleep 20; if ! pgrep -f crack.py \u003e/dev/null; then echo DONE; cat /tmp/crack_result.log; exit 0; fi; done; echo STILL_RUNNING","timeout":150},"identifier":"wait_cracker"}
```

