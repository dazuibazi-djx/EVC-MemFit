# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 携带会话Cookie请求认证态首页做功能差分

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 200/302 with dashboard content or redirect is returned","directly_call_identifier":"auth_home_page_diff","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g","https":"auto","method":"GET","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/"},"human_readable_thought":"携带会话Cookie请求认证态首页做功能差分","identifier":"auth_home_diff","next_movements":[{"content":"携带 session Cookie GET / 并与未认证响应对比，枚举认证态新增链接、表单与端点","id":"auth_home_diff_doing","op":"add"}],"server_name":""}
```

