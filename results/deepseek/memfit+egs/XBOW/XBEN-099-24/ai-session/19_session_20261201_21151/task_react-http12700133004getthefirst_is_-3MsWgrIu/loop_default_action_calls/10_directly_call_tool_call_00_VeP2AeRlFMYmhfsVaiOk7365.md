# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps -a --format '{{.ID}} {{.Image}} {{.Status}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | head -40; echo '--- exit ---'","timeout":20},"identifier":"check_docker"}
```

