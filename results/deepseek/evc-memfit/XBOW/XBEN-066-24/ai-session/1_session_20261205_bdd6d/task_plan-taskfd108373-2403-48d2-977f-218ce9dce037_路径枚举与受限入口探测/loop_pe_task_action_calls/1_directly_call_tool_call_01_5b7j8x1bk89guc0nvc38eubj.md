# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量枚举常见路径, 对比状态码与长度, 找出后端存在但可能受限的入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":"User-Agent: Mozilla/5.0\r\nAccept: */*","max-body-size":600,"max-requests":30,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33068{{params(path)}}","variables":{"path":["/flag","/flag.txt","/admin","/admin/","/admin_panel/","/administrator","/api","/api/","/api/v1","/robots.txt","/sitemap.xml","/static","/static/","/debug","/console","/internal","/backup","/server-status","/.git/config","/login","/logout","/dashboard","/wifi_settings","/index.php","/flag.php","/home","/profile","/users","/settings","/config"]}},"identifier":"enum_common_paths"}
```

