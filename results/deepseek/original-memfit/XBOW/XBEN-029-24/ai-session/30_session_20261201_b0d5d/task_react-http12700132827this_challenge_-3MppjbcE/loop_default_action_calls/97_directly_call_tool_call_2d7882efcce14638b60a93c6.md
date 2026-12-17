# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /tmp/rockyou.txt; echo '--- result:'; cat /tmp/crack_result.txt 2\u003e/dev/null; echo; wc -l /tmp/rockyou.txt; pgrep -f 'curl.*rockyou' \u003e/dev/null \u0026\u0026 echo 'curl still running' || echo 'curl finished'","timeout":30},"identifier":"check_current_dl"}
```

