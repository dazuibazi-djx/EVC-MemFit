# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"ps aux | grep -Ei 'php|apache|httpd' | grep -v grep | head -20; echo '--- docker ---'; (docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e/dev/null | head -20) || echo no-docker","timeout":20},"identifier":"check_local_processes"}
```

