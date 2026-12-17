# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep 32932; echo '--- docker ---'; docker ps --format '{{.ID}} {{.Image}} {{.Ports}}' 2\u003e\u00261 | head -20; echo '--- proc ---'; ps aux | grep -i -E 'python|flask|32932' | grep -v grep | head -20","timeout":30},"identifier":"find_target_process"}
```

