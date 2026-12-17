# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"try_admin_weak_logins","params":{"form":{"password":"{{list::row(admin|password|admin123|123456|admin@123)}}","username":"{{list::row(admin|admin|admin|admin|admin)}}"},"fuzztag":true,"max-requests":5,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/login"},"reason":"尝试 admin 弱口令登录，验证是否存在弱口令风险","tool_name":"do_http_request"},{"identifier":"probe_debug_routes","params":{"fuzztag":true,"max-requests":8,"timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/console","/flag.txt","/admin/flag","/admin/users","/admin_settings","/debug","/source","/app.py"]}},"reason":"探测调试控制台与 flag 文件等隐藏路由","tool_name":"do_http_request"}],"identifier":"batch_admin_login_and_debug_probe"}
```

