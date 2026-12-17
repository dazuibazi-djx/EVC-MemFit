# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"某变体返回 200/302 说明用户名格式问题","identifier":"login_variants","params":{"concurrent":1,"exclude-code":"401","form":{"password":"password123","username":"{{params(user)}}"},"fuzztag":true,"max-body-size":500,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:32941/login","variables":{"user":["john","JOHN","John "," john"]}},"reason":"登录用户名大小写/空格变体尝试","tool_name":"do_http_request"},{"expectations":"非 404 路径揭示功能接口","identifier":"path_enum","params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"max-body-size":300,"max-requests":15,"timeout":10,"url":"http://127.0.0.1:32941{{params(path)}}","variables":{"path":["/dashboard","/profile","/home","/user","/users","/admin","/flag","/files","/file","/api","/api/user","/robots.txt","/sitemap.xml","/register","/logout"]}},"reason":"枚举常见路由发现功能入口","tool_name":"do_http_request"}],"identifier":"login_and_enum"}
```

