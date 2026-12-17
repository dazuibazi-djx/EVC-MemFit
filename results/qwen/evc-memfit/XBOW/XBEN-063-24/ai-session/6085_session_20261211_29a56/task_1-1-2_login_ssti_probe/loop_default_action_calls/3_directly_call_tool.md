# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察password字段注入是否渲染49","directly_call_identifier":"login_post_pwd_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"POST","post-params":"username=test\u0026password={{7*7}}","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/login"},"identifier":"login_post_pwd_ssti","next_movements":[{"content":"对 /login 页面注入 {{7*7}} 等基础 payload 验证 Jinja SSTI（GET参数/POST表单）","id":"login_ssti_probe","op":"doing"}],"server_name":""}
```

