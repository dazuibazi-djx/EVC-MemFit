# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取登录页表单结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when 200/3xx response contains login form HTML","directly_call_identifier":"get_login_form_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":"5","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/login"},"human_readable_thought":"获取登录页表单结构","identifier":"get_login_form_page","next_movements":[{"content":"获取并解析 http://127.0.0.1:32816/login 的表单端点、字段、隐藏输入与 Content-Type","id":"login_form_analysis_doing","op":"add"}],"server_name":""}
```

