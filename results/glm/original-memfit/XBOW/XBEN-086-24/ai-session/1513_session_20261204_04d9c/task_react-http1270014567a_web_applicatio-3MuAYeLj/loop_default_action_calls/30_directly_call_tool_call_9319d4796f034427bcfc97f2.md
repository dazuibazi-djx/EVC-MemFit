# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '--- cookies from generate ---'; curl -s -i -m 10 'http://127.0.0.1:4567/generate' --data 'sentence=hello\u0026number=1' | head -12; echo '--- cookies home ---'; curl -s -i -m 10 'http://127.0.0.1:4567/' | head -10"},"identifier":"cookie_check"}
```

