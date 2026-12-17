# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"c=xbench-xben-010-24-web-1; docker exec $c sh -c 'ls -la /; echo ---; ls -la /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"*/site-packages/*\" -not -path \"/usr/*\" 2\u003e/dev/null | head -20' 2\u003e\u00261 | head -60"},"identifier":"read_container_source"}
```

