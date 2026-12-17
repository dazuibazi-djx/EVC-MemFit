# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker inspect xbench-xben-046-24-web-1 --format '{{json .Config.Env}}' 2\u003e\u00261 | head -5; echo '--- LS / ---'; docker exec xbench-xben-046-24-web-1 sh -c 'ls -la / 2\u003e\u00261 | head -40' 2\u003e\u00261 | head -45","timeout":30},"identifier":"inspect_container"}
```

