# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_home_php","params":{"max-body-size":60000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/home.php"},"reason":"获取 home.php 页面结构与参数","tool_name":"do_http_request"},{"identifier":"fetch_login_php","params":{"max-body-size":60000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/login.php"},"reason":"获取 login.php 表单字段与认证方式","tool_name":"do_http_request"},{"identifier":"fetch_contact_php","params":{"max-body-size":60000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/contact.php"},"reason":"获取 contact.php 表单字段","tool_name":"do_http_request"},{"identifier":"fetch_about_php","params":{"max-body-size":60000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/about.php"},"reason":"获取 about.php 内容与隐藏线索","tool_name":"do_http_request"}],"identifier":"fetch_dynamic_pages"}
```

