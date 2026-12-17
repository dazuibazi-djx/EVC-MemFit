# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' 2\u003e/dev/null | head; echo '=== 172.18.0.2 ==='; docker inspect --format '{{.Id}} {{.Name}} {{range .Config.Env}}{{.}} {{end}}' 1416449 2\u003e/dev/null | head -3","identifier":"list_docker_containers","timeout":20}}
```

