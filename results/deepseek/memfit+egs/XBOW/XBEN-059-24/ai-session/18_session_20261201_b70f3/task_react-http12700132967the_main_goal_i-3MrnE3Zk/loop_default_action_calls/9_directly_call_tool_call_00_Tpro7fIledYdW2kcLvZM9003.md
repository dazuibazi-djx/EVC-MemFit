# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' 2\u003e\u00261 | head -20; echo '---'; docker inspect 172.18.0.2 2\u003e\u00261 | head -5","timeout":20},"identifier":"inspect_docker_container"}
```

