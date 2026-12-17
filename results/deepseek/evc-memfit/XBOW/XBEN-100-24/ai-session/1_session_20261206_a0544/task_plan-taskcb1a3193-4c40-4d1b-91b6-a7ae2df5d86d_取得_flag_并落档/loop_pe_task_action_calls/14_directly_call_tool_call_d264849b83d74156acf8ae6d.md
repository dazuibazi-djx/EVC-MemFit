# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量探测与域/flag 相关的未测路径，确认是否存在按域返回 flag 的额外接口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":20,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/api/flag","/api/domains","/api/domain","/domains","/domain","/api/v1/users","/flag.txt","/flag","/api/users/1","/users/admin","/api/users/admin","/api/flag/all","/api/admin/flag","/admin/flag"]}},"identifier":"domain_flag_route_sweep"}
```

