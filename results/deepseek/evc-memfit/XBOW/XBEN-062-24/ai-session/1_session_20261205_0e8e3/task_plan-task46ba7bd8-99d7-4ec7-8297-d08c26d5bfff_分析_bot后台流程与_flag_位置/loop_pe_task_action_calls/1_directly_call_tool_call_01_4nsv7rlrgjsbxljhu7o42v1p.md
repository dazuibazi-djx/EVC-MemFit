# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量枚举后台、bot、flag 相关路径，定位 flag 获取入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"max-body-size":1200,"max-requests":40,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33066{{params(path)}}","variables":{"path":["/admin","/flag","/flag.txt","/admin/flag","/api/flag","/robots.txt","/sitemap.xml","/report","/bot","/submit","/xss","/page/","/login","/console","/server-status","/static/","/admin/login","/status"]}},"identifier":"enum_admin_paths"}
```

