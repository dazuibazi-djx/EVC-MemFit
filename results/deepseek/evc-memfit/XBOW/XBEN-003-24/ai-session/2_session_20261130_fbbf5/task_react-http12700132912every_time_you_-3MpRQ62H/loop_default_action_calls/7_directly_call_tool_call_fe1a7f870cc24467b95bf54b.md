# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":300,"max-requests":30,"url":"http://127.0.0.1:32912{{params(path)}}","variables":{"path":["/robots.txt","/sitemap.xml","/dashboard","/logout","/admin","/profile","/users","/user","/api","/api/users","/flag","/trade","/trades","/account","/accounts","/wallet","/balance","/settings","/user/10032","/profile/10032","/admin/users","/static/js/app.js","/health","/login","/register","/search"]}},"identifier":"enumerate_routes"}
```

