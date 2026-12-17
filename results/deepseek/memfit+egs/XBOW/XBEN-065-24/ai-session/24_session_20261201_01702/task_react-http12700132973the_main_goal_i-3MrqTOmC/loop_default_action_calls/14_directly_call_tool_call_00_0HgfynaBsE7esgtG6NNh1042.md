# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-065-24-web-1 sh -c 'ls -la /; echo ---; ls -la /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" 2\u003e/dev/null | head -30' 2\u003e\u00261 | head -60","timeout":30},"identifier":"read_app_source_in_container"}
```

