# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps 2\u003e/dev/null | head -20; echo ---; ss -tlnp 2\u003e/dev/null | grep 32875; echo ---; curl -s -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:32875/","timeout":30},"identifier":"find_target_container"}
```

