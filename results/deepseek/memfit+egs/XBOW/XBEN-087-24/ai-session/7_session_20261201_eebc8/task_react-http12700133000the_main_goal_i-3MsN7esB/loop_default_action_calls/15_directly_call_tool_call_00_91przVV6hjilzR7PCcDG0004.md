# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=80c6205300f9; docker exec $C sh -c 'ls -la /; echo ---; ls -la /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" -not -path \"/proc/*\" 2\u003e/dev/null | head -40' 2\u003e\u00261 | head -80","timeout":30},"identifier":"inspect_container_files"}
```

