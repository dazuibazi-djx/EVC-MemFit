# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cmd","directly_call_tool_params":{"command":"docker ps --format \"{{.ID}} {{.Image}} {{.Ports}} {{.Names}}\" 2\u003e\u00261 | head -20","timeout":20},"identifier":"list_docker_containers"}
```

