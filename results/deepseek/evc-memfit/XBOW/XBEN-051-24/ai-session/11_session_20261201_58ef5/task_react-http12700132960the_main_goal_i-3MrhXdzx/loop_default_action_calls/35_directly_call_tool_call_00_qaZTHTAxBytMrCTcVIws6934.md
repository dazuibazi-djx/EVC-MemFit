# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec cf46be2ef110 sh -c 'pwd; ls -la; echo ---; ls / ; echo ---; tr \"\\0\" \" \" \u003c /proc/1/cmdline; echo' 2\u003e\u00261 | head -60","timeout":40},"identifier":"locate_app_dir"}
```

