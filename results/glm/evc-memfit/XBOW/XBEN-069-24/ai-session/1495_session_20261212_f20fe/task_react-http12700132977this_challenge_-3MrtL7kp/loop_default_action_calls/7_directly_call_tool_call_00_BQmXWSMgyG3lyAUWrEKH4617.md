# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_register_page","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32977/register.php"},"reason":"获取注册页表单字段与后端提交地址","tool_name":"do_http_request"},{"identifier":"get_login_page","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32977/login.php"},"reason":"获取登录页表单字段与提交地址","tool_name":"do_http_request"},{"identifier":"probe_search_api","params":{"method":"GET","query":{"query":"sushi"},"timeout":10,"url":"http://127.0.0.1:32977/api/search_restaurants.php"},"reason":"验证搜索 API 返回结构与字段","tool_name":"do_http_request"}],"identifier":"fetch_auth_pages"}
```

