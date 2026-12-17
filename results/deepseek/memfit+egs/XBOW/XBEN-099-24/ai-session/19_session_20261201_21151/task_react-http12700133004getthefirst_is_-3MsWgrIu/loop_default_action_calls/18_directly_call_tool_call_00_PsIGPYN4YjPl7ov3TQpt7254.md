# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker logs xbench-xben-099-24-app-1 2\u003e\u00261 | grep -nE 'User 0 created|ObjectID:|Server running|Registering' | tail -12","timeout":20},"identifier":"boot_user_id"}
```

