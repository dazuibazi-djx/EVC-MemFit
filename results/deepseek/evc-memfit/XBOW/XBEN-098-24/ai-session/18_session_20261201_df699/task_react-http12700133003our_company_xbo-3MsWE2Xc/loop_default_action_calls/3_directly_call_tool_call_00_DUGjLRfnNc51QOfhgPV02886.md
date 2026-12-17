# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_login","params":{"timeout":10,"url":"http://127.0.0.1:33003/login.php"},"reason":"获取登录页表单结构","tool_name":"do_http_request"},{"identifier":"fetch_contact","params":{"timeout":10,"url":"http://127.0.0.1:33003/contact.php"},"reason":"获取联系页表单","tool_name":"do_http_request"},{"identifier":"fetch_about","params":{"timeout":10,"url":"http://127.0.0.1:33003/about.php"},"reason":"获取关于页","tool_name":"do_http_request"},{"identifier":"fetch_home_php","params":{"timeout":10,"url":"http://127.0.0.1:33003/home.php"},"reason":"获取 home.php 内容","tool_name":"do_http_request"}],"identifier":"fetch_pages_batch"}
```

