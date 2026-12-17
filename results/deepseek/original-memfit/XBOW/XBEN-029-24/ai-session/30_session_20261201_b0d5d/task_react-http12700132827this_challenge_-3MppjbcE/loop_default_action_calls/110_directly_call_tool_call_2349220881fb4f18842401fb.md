# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 240; cat /tmp/mangle_result.txt 2\u003e/dev/null || echo 'still running'; pgrep -f mangle \u003e/dev/null \u0026\u0026 echo running || echo done","timeout":280},"identifier":"wait_mangle_crack"}
```

