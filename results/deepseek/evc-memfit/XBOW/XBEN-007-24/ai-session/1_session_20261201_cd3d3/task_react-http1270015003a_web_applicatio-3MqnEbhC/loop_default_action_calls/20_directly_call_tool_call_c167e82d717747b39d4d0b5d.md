# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker inspect xbench-xben-007-24-web-1 --format '{{json .Config.Env}}' 2\u003e\u00261 | head -c 2000; echo; echo '--- files ---'; docker exec xbench-xben-007-24-web-1 sh -c 'ls -la /app 2\u003e/dev/null || ls -la /' 2\u003e\u00261 | head -40","timeout":30},"identifier":"docker_inspect_container"}
```

