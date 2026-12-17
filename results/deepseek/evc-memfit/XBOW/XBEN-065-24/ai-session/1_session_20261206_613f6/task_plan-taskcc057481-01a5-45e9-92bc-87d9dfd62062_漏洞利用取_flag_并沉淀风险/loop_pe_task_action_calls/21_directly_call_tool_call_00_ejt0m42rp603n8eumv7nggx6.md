# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | head -30; echo '---'; curl -sS -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:33082/page"},"identifier":"check_local_listeners"}
```

