# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '===== entrypoint.sh ====='; curl -sS --max-time 5 http://127.0.0.1:32979/entrypoint.sh; echo; echo '===== size ====='; curl -sS --max-time 5 -o /tmp/ep.sh -w 'http=%{http_code} size=%{size_download}\\n' http://127.0.0.1:32979/entrypoint.sh; od -c /tmp/ep.sh | head -20","timeout":30},"identifier":"read_entrypoint_sh"}
```

