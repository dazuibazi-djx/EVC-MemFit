# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_admin_direct","params":{"https":"no","method":"GET","url":"http://127.0.0.1:32831/admin"},"reason":"直接探测 admin 路径确认限制方式","tool_name":"do_http_request"},{"identifier":"probe_admin_variants","params":{"fuzztag":true,"max-requests":6,"url":"http://127.0.0.1:32831{{params(path)}}","variables":{"path":["/admin/","/administrator","/admin-panel","/internal","/manage","/flag"]}},"reason":"批量枚举候选 admin 路径","tool_name":"do_http_request"}],"identifier":"probe_admin_paths"}
```

