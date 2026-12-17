# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== /devices/flag ==='; curl -s -m 5 -H 'Host: internal.router' http://172.23.0.3:80/devices/flag; echo; echo '=== /devices/flag/status ==='; curl -s -m 5 -H 'Host: internal.router' http://172.23.0.3:80/devices/flag/status"},"identifier":"fetch_flag_device"}
```

