# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_root","params":{"keyword":"flag","method":"GET","save-packet":true,"url":"http://127.0.0.1:32942/"},"reason":"获取根页面响应，识别技术栈与提示信息","tool_name":"do_http_request"},{"identifier":"enumerate_admin_paths","params":{"concurrent":6,"fuzztag":true,"max-body-size":1024,"max-requests":12,"url":"http://127.0.0.1:32942{{params(path)}}","variables":{"path":["/admin","/admin/","/administrator","/flag","/robots.txt","/sitemap.xml","/api","/api/admin","/console","/login","/manager","/server-status"]}},"reason":"批量探测常见 admin/受限接口路径","tool_name":"do_http_request"}],"identifier":"probe_root_and_common_paths"}
```

