# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, identify Docker container IP or find accessible SSH endpoint for the CTF target","directly_call_identifier":"find_container_ssh","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.Names}} {{.Image}} {{.Ports}}' 2\u003e/dev/null; echo '---'; ip addr show 2\u003e/dev/null | grep -E 'inet ' | head -10; echo '---'; ss -tlnp 2\u003e/dev/null | grep -E ':22|:32' | head -10","timeout":10}}
```

