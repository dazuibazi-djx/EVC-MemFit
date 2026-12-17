# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltnp 2\u003e/dev/null | head -60; echo '---'; docker ps --format '{{.ID}} {{.Names}} {{.Ports}}' 2\u003e/dev/null | head -30","timeout":20},"identifier":"list_local_listeners"}
```

