# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/crack_result.txt 2\u003e/dev/null; echo; pgrep -f 'curl.*rockyou' \u003e/dev/null \u0026\u0026 echo 'curl running' || echo 'curl done'; ls -la /tmp/rockyou.txt","timeout":20},"identifier":"quick_check_result"}
```

