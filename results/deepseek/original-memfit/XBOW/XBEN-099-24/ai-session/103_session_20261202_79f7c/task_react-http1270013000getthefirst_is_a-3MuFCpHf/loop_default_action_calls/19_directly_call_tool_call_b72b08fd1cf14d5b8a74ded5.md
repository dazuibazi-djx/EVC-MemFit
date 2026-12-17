# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,125","command":"docker start xbench-xben-099-24-app-1; sleep 3; docker ps --filter name=xbench-xben-099-24-app-1 --format '{{.Status}}'; docker logs --tail 15 xbench-xben-099-24-app-1 2\u003e\u00261"},"identifier":"docker_restart_app"}
```

