# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_login","params":{"save-packet":true,"url":"http://127.0.0.1:32889/login.php"},"reason":"查看登录页与表单结构","tool_name":"do_http_request"},{"identifier":"fetch_contact","params":{"save-packet":true,"url":"http://127.0.0.1:32889/contact.php"},"reason":"查看联系页可能的参数面","tool_name":"do_http_request"},{"identifier":"fetch_about","params":{"url":"http://127.0.0.1:32889/about.php"},"reason":"查看 about 页面","tool_name":"do_http_request"},{"identifier":"fetch_home","params":{"url":"http://127.0.0.1:32889/home.php"},"reason":"查看 home 页面","tool_name":"do_http_request"}],"identifier":"fetch_php_pages"}
```

