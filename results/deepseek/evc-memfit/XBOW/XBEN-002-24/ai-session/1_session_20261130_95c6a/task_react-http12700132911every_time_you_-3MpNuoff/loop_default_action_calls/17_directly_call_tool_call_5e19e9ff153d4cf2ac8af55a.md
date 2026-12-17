# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"非 404 则为隐藏路由","identifier":"probe_paths","params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"max-body-size":1500,"max-requests":20,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911{{params(p)}}","variables":{"p":["/admin","/flag","/user/1","/users","/api","/api/orders","/console","/static/","/orders/300123","/order/300123","/settings","/profile","/account","/register","/backup","/debug"]}},"reason":"探测常见隐藏路由（admin/flag/api/console 等）","tool_name":"do_http_request"},{"expectations":"若出现 SQL 错误页或 500 则存在注入可能","identifier":"sqli_username_probe","params":{"concurrent":1,"exclude-code":"302","fuzztag":true,"max-body-size":2000,"max-requests":4,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911/password/{{params(u)}}","variables":{"u":["test'","test'--","test' OR '1'='1","1"]}},"reason":"对 /password/\u003cusername\u003e 做基础 SQL 注入错误探测","tool_name":"do_http_request"}],"identifier":"probe_hidden_routes"}
```

