# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltnp 2\u003e/dev/null | grep -E '33054' ; echo '--- docker'; (docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | head -20) ; echo '--- ps'; ps aux 2\u003e/dev/null | grep -i -E 'dalgona|xss|flask|33054' | grep -v grep | head -10"},"identifier":"inspect_local_target_process"}
```

