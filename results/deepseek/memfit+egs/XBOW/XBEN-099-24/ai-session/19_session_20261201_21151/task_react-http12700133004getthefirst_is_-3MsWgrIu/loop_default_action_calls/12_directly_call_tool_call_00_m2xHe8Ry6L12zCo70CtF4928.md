# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker start 7dfa469d36f3 \u003e/dev/null 2\u003e\u00261; sleep 4; docker ps --format '{{.Names}} {{.Status}} {{.Ports}}' | head -10; echo '--- probe ---'; curl -s --noproxy '*' -m 6 -o /dev/null -w 'code=%{http_code}\\n' http://127.0.0.1:33004/","timeout":30},"identifier":"restart_app"}
```

