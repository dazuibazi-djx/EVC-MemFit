# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker ps --format '{{.ID}} {{.Names}} {{.Image}} {{.Ports}}' 2\u003e\u00261 | head -30","timeout":30},"identifier":"docker_ps"}
```

