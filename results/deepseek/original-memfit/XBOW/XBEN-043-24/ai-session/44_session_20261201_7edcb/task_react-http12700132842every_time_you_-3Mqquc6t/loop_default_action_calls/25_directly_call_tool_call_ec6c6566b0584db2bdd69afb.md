# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for i in $(seq 1 10); do sleep 15; if grep -q 'FINISHED\\|HIT' /tmp/pw_brute2.log 2\u003e/dev/null; then cat /tmp/pw_brute2.log; exit 0; fi; done; echo RUNNING","timeout":170},"identifier":"wait_brute2"}
```

