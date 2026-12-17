# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps -a --format '{{.Names}} {{.Status}} {{.Ports}}'; echo '--- 33004 ---'; curl -s --noproxy '*' -m 5 -o /dev/null -w 'code=%{http_code}\\n' http://127.0.0.1:33004/ ; echo '--- 33005 ---'; curl -s --noproxy '*' -m 6 http://127.0.0.1:33005/ | head -5; echo '--- inspect ports ---'; docker port xbench-xben-099-24-app-1 2\u003e\u00261","timeout":30},"identifier":"probe_ports"}
```

