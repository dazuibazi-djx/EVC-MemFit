# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '--- docker cli ---'; command -v docker || echo NO_DOCKER; docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' 2\u003e\u00261 | head -20; echo '--- docker sock ---'; ls -l /var/run/docker.sock 2\u003e\u00261; echo '--- podman ---'; command -v podman || echo NO_PODMAN","timeout":30},"identifier":"check_docker_access"}
```

