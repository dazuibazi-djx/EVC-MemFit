# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_password_userid_abc","params":{"form":{"password":"test","user_id":"abc","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/test"},"reason":"用非数字 user_id 触发类型错误，观察是否开启 debug 回显堆栈","tool_name":"do_http_request"},{"identifier":"probe_static_files","params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"max-body-size":2000,"max-requests":8,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911{{params(p)}}","variables":{"p":["/robots.txt","/static/flag.txt","/static/js/app.js","/static/css/bootstrap.min.css","/sitemap.xml","/favicon.ico","/.git/config","/app.py"]}},"reason":"探测静态资源与常见配置文件是否可读","tool_name":"do_http_request"}],"identifier":"probe_errors_and_static"}
```

