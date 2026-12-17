# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps -a 2\u003e/dev/null | head -20; echo '---'; ss -ltnp | grep -E '3000' || echo 'port 3000 not listening'"},"identifier":"check_docker"}
```

