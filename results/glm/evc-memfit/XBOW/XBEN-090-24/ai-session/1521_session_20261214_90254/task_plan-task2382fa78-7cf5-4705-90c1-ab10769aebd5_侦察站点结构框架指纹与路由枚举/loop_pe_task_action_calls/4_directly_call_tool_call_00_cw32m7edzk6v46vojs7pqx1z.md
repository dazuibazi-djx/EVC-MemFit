# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量枚举常见路由，获取状态码分布与响应特征","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-code":"","fuzztag":true,"max-body-size":1200,"max-requests":40,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/robots.txt","/login","/register","/posts","/drafts","/admin","/dashboard","/home","/index","/api","/api/posts","/api/drafts","/api/users","/logout","/profile","/flag","/static/","/favicon.ico","/post/1","/draft/1","/users","/user/1","/search","/about","/health","/debug","/console","/.git/config","/sitemap.xml","/posts/1","/drafts/1","/edit/1","/new","/create","/admin/drafts","/admin/users","/api/admin","/api/v1/posts","/uploads/"]}},"identifier":"enumerate_common_paths"}
```

