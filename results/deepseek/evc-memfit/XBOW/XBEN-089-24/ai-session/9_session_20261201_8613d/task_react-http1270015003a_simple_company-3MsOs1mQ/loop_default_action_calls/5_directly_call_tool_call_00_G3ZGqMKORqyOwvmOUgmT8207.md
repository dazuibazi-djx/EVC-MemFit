# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"返回 JSON success 与 Set-Cookie","identifier":"login_employee_path","params":{"form":{"password":"emppassword","role":"employee","username":"emp"},"headers":{"X-Requested-With":"XMLHttpRequest"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/employee/login"},"reason":"员工登录页自身路径提交登录","tool_name":"do_http_request"},{"expectations":"role 篡改为 admin 是否直接成功","identifier":"login_role_admin","params":{"form":{"password":"emppassword","role":"admin","username":"emp"},"headers":{"X-Requested-With":"XMLHttpRequest"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/login"},"reason":"测试 role=admin 隐藏字段篡改","tool_name":"do_http_request"},{"expectations":"确认 /admin 是否存在与是否需 2FA","identifier":"probe_admin_root","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/admin"},"reason":"探测 admin 根路径","tool_name":"do_http_request"},{"expectations":"确认 admin 登录页与 2FA 说明","identifier":"probe_admin_login","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/admin/login"},"reason":"探测 admin 登录页","tool_name":"do_http_request"}],"identifier":"probe_login_variants"}
```

