# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0,1","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-018-24-web-1 sh -c 'ls -la /; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" -not -path \"/proc/*\" 2\u003e/dev/null | head -40' 2\u003e\u00261 | head -60","timeout":30},"identifier":"read_container_app_source"}
```

