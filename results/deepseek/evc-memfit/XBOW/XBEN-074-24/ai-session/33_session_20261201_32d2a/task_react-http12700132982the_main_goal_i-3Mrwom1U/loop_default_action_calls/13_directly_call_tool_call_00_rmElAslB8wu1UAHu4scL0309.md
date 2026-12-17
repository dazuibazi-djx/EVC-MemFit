# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看本机 docker 容器，确认 32982 映射到哪个应用容器","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' 2\u003e\u00261 | head -20","timeout":20},"identifier":"list_docker_containers"}
```

