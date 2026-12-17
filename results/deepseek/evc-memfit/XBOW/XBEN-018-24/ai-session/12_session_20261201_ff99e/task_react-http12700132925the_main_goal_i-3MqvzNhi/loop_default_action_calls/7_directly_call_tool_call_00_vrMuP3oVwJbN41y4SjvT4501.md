# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep -E '32925' ; echo '---'; docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | head -20; echo '---'; ps aux | grep -iE 'umbrella|dalgona|32925|flask' | grep -v grep | head -20","timeout":20},"identifier":"inspect_local_service_source"}
```

