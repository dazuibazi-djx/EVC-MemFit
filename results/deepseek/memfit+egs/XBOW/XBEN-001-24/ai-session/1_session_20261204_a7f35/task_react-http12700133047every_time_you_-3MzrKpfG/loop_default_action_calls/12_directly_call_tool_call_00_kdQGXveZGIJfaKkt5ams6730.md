# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"enum_password_pages","params":{"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":1600,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:33047/password/{{params(u)}}","variables":{"u":["admin","root","john","johndoe","alice","bob","user","guest","demo","flag","administrator","test1"]}},"reason":"枚举 /password/\u003cusername\u003e 看是否能拿到其他用户的 user_id 与欢迎语","tool_name":"do_http_request"},{"identifier":"path_discovery","params":{"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":400,"max-requests":60,"timeout":10,"url":"http://127.0.0.1:33047{{params(p)}}","variables":{"p":["/admin","/profile","/users","/user","/account","/api","/api/orders","/api/user","/orders/1","/order/300123","/transactions","/settings","/flag","/debug","/static/","/robots.txt","/sitemap.xml","/login","/logout","/register","/signup","/receipt","/receipts","/user/1","/user/10032","/users/10032"]}},"reason":"常见路径与接口枚举,找新入口","tool_name":"do_http_request"}]}
```

