# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量探测常见路由，建立路由状态矩阵并寻找 admin 详情入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":400,"max-requests":12,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/users","/user","/api/user","/admin","/profile","/search","/robots.txt","/api/users","/api/admin","/api","/static/js/scripts.js","/favicon.ico"]}},"identifier":"probe_common_routes"}
```

