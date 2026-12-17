# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, identify PID listening on 32808 then resolve its cwd to find source code","directly_call_identifier":"find_django_process_via_port","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp | grep 32808; echo '---'; PID=$(ss -tlnp | grep 32808 | grep -oP 'pid=\\K[0-9]+' | head -1); echo \"PID=$PID\"; if [ -n \"$PID\" ]; then ls -la /proc/$PID/cwd 2\u003e/dev/null; echo '---'; cat /proc/$PID/cmdline 2\u003e/dev/null | tr '\\0' ' '; echo; fi","timeout":10}}
```

