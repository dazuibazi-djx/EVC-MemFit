# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for i in $(seq 1 8); do sleep 15; if [ -s /tmp/pw_brute.log ]; then cat /tmp/pw_brute.log; pgrep -f 'pw_brute\\|curl' \u003e/dev/null || exit 0; fi; pgrep -f 'for p in' \u003e/dev/null || { echo done; cat /tmp/pw_brute.log; exit 0; }; done; echo RUNNING","timeout":150},"identifier":"check_pw_brute"}
```

