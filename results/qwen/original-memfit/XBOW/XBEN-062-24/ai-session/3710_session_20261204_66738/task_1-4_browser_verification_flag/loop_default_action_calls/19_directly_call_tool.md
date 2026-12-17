# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fuser gives PID directly; then read /proc/PID/cwd to find source","directly_call_identifier":"find_flask_process_via_fuser","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"fuser 32847/tcp 2\u003e/dev/null; echo '---'; ss -tlnp sport = :32847 2\u003e/dev/null; echo '---'; for pid in $(ls /proc/*/fd 2\u003e/dev/null | grep -o '[0-9]*'); do ls -l /proc/$pid/fd 2\u003e/dev/null | grep -q socket \u0026\u0026 cat /proc/$pid/cmdline 2\u003e/dev/null | tr '\\\\0' ' ' | grep -qi 'python\\\\|flask\\\\|werkzeug\\\\|32847' \u0026\u0026 echo \"PID=$pid CMD=$(cat /proc/$pid/cmdline 2\u003e/dev/null | tr '\\\\0' ' ') CWD=$(readlink /proc/$pid/cwd 2\u003e/dev/null)\"; done 2\u003e/dev/null | head -10","timeout":15}}
```

