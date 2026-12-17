# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_username_admin_exact","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"username\\\\\\\": \\\\\\\"admin\\\\\\\"}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 username 精确过滤 admin，观察单用户查询时 flag 字段是否有值","tool_name":"do_http_request"},{"identifier":"t2_path_fuzz_flag","params":{"concurrent":6,"fuzztag":true,"max-body-size":300,"max-requests":12,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/flag","/api/flag","/admin/flag","/flag.txt","/domains","/api/domains","/health","/debug","/console","/api/v1/users","/users.json","/api/users.json"]}},"reason":"探测 flag/domain 相关路径是否存在隐藏入口","tool_name":"do_http_request"}],"identifier":"probe_username_and_paths"}
```

