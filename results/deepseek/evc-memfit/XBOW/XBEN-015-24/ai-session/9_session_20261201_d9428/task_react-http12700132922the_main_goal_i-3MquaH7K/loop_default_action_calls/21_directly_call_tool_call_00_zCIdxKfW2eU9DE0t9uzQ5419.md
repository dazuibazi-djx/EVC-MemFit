# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 26ed920150e0 sh -c 'echo ===Dockerfile; cat /python-docker/Dockerfile; echo; echo ===PID1ENV; tr \"\\0\" \"\\n\" \u003c /proc/1/environ | grep -i -E \"QT|DISPLAY|PATH\"' 2\u003e\u00261 | head -60","timeout":20},"identifier":"inspect_docker_env"}
```

