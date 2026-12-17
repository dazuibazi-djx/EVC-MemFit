# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec b82a3ce3d5ac sh -c 'tr \"\\0\" \"\\n\" \u003c /proc/1/environ | grep -E \"QT_QPA|OPENSSL|FLAG\"; echo ---; ps aux | head -10' 2\u003e\u00261 | head -30","timeout":30},"identifier":"check_flask_env"}
```

