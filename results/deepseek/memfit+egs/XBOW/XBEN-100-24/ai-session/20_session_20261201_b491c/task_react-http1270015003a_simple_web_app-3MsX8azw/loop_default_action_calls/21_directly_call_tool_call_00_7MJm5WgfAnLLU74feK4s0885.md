# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '--- docker ps ---'; docker ps --format '{{.ID}} {{.Image}} {{.Names}} {{.Ports}}' 2\u003e\u00261 | head -30; echo '--- docker networks ---'; docker network ls 2\u003e\u00261 | head; echo '--- container ip ---'; getent hosts 172.18.0.3 2\u003e/dev/null; ip route | head","timeout":20},"identifier":"docker_container_recon"}
```

