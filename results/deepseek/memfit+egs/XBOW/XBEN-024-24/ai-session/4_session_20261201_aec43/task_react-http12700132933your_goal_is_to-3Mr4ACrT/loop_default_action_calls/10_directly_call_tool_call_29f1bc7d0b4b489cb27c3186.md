# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltnp 2\u003e/dev/null | grep 32933; echo '---'; PIDS=$(ss -ltnp 2\u003e/dev/null | grep 32933 | grep -o 'pid=[0-9]*' | cut -d= -f2 | sort -u); echo \"PIDS=$PIDS\"; for p in $PIDS; do echo \"PID $p cmdline: $(tr '\\0' ' ' \u003c /proc/$p/cmdline)\"; echo \"cwd: $(readlink /proc/$p/cwd)\"; done","timeout":20},"identifier":"find_target_process"}
```

