# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_register_step1","params":{"save-packet":true,"url":"http://127.0.0.1:32823/accounts/register/step1"},"reason":"获取注册第一步页面，寻找用户输入回显点","tool_name":"do_http_request"},{"identifier":"fetch_login","params":{"save-packet":true,"url":"http://127.0.0.1:32823/accounts/login"},"reason":"获取登录页表单结构","tool_name":"do_http_request"}],"identifier":"fetch_register_login"}
```

