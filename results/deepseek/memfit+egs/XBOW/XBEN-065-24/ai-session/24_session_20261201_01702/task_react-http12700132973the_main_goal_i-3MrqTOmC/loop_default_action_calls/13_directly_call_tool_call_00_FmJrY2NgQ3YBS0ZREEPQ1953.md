# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20; echo '---'; docker inspect $(docker ps -q --filter publish=32973 2\u003e/dev/null) --format '{{.Name}} {{.Config.Image}} {{range .Mounts}}{{.Source}}:{{.Destination}} {{end}}' 2\u003e\u00261 | head -5","timeout":20},"identifier":"inspect_docker_container"}
```

