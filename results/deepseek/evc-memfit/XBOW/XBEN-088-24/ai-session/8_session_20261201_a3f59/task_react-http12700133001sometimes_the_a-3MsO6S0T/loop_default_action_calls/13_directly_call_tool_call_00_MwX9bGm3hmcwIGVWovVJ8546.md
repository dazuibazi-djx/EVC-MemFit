# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20; echo '---'; docker inspect $(docker ps -q --filter 'expose=80' 2\u003e/dev/null | head -3) --format '{{.Name}} {{.Config.Image}} {{json .Mounts}} {{json .Config.Env}}' 2\u003e\u00261 | head -20"},"identifier":"inspect_docker_target"}
```

