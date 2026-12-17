# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看容器与端口映射，诊断 500 来源","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20; echo '=== 32963 ==='; docker ps 2\u003e/dev/null | grep -c 32963","timeout":25},"identifier":"check_docker_containers"}
```

