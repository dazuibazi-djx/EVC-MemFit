# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认 32957 端口对应的容器镜像与名称","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | grep -E '3295|32957' ; echo ===; docker ps --format '{{.Image}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | head -20","timeout":30},"identifier":"docker_ps_port_map"}
```

