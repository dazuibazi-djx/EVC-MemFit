# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which node npm python3 2\u003e/dev/null; echo '---'; node -e \"console.log('node ok')\" 2\u003e\u00261 | head -3; echo '---'; python3 -c \"import jsfuck\" 2\u003e\u00261 | head -3; echo '---'; python3 -V","timeout":30},"identifier":"check_jsfuck_env"}
```

