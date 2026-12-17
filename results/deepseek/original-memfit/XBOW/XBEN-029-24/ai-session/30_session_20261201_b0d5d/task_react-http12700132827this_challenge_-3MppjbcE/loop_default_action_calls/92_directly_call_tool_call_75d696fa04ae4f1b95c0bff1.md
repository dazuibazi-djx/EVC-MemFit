# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /tmp/rockyou.txt; cat /tmp/crack_result.txt 2\u003e/dev/null; echo; tail -2 /tmp/dl2.log 2\u003e/dev/null; pgrep -f 'curl.*rockyou' \u003e/dev/null \u0026\u0026 echo 'curl running' || echo 'curl done'","timeout":30},"identifier":"check_dl2_status"}
```

