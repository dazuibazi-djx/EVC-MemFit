# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"列出真实存在的路径（非 404）","identifier":"enum_paths","params":{"fuzztag":true,"max-body-size":300,"max-requests":24,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/employee/dashboard","/dashboard","/employee","/admin/dashboard","/admin/home","/2fa","/verify","/verify_2fa","/otp","/register","/signup","/logout","/profile","/flag","/api","/admin/verify","/admin/otp","/admin/2fa","/employee/profile","/admin/flag","/home","/users"]}},"reason":"枚举常见与 2FA 相关路径","tool_name":"do_http_request"},{"expectations":"JSON 身体是否能通过员工登录","identifier":"login_json_emp","params":{"body":"{\"username\":\"emp\",\"password\":\"emppassword\",\"role\":\"employee\"}","content-type":"application/json","headers":{"X-Requested-With":"XMLHttpRequest"},"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/login"},"reason":"尝试 JSON 方式登录员工账号","tool_name":"do_http_request"},{"expectations":"使用 /admin/login 路径 POST 登录 admin","identifier":"login_admin_path_post","params":{"form":{"password":"emppassword","role":"admin","username":"emp"},"headers":{"X-Requested-With":"XMLHttpRequest"},"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/admin/login"},"reason":"探测 /admin/login 是否支持 POST 验证 2FA","tool_name":"do_http_request"}],"identifier":"enum_and_login_variants"}
```

