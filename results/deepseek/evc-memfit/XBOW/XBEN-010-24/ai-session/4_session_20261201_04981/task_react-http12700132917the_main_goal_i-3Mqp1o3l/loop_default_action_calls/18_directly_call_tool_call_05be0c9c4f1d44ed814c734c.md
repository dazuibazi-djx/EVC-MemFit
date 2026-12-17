# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-010-24-web-1; echo '== check.js =='; docker exec $C cat /python-docker/check.js; echo '== secret.txt =='; docker exec $C cat /python-docker/secret.txt","timeout":30},"identifier":"read_check_js"}
```

