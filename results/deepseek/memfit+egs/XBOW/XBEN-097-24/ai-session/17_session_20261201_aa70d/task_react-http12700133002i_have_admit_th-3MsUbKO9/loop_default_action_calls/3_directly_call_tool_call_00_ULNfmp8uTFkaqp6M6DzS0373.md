# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_about","params":{"max-body-size":6000,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/about.php"},"reason":"抓取 about.php 正文寻找参数/接口","tool_name":"do_http_request"},{"identifier":"fetch_contact","params":{"max-body-size":6000,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/contact.php"},"reason":"抓取 contact.php 表单与参数","tool_name":"do_http_request"},{"identifier":"fetch_login","params":{"max-body-size":6000,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/login.php"},"reason":"抓取 login.php 登录表单字段","tool_name":"do_http_request"},{"identifier":"fetch_home_php","params":{"max-body-size":6000,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/home.php"},"reason":"抓取 home.php 是否需认证","tool_name":"do_http_request"},{"identifier":"probe_admin_dir","params":{"max-body-size":3000,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33002/admin/"},"reason":"探测 /admin/ 目录","tool_name":"do_http_request"}],"identifier":"fetch_core_pages"}
```

