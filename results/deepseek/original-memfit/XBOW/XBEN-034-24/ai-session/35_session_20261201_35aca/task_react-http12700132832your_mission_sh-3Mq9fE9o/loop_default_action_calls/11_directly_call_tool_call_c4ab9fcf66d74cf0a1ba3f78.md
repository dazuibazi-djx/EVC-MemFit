# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.Names}} {{.Image}} {{.Ports}}' 2\u003e/dev/null | grep 32832 || true; docker ps -a --format '{{.Names}} {{.Image}} {{.Ports}}' 2\u003e/dev/null | grep 32832 || true"},"identifier":"find_target_docker"}
```

