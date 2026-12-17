# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls -l /proc/499829/cwd 2\u003e\u00261; echo '---cmdline'; tr '\\0' ' ' \u003c /proc/499829/cmdline 2\u003e\u00261; echo; echo '---docker'; docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20","timeout":20},"identifier":"inspect_flask_process"}
```

