# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"pwd; ls -la; find . -maxdepth 3 -name '*.py' -o -maxdepth 3 -name '*.db' -o -maxdepth 3 -name '*.sqlite*' | head -50","timeout":20},"identifier":"inspect_workspace_files"}
```

