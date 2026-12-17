# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察认证后/profile页面是否含Jinja渲染点","directly_call_identifier":"get_profile_auth","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.atN0aA.DlLrZZGoraf69Bgix2tesj-NjxM","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/profile"},"identifier":"fetch_profile_with_session","next_movements":[{"content":"用test:test登录后探测认证上下文的Jinja渲染点与SSTI","id":"auth_session_probe","op":"doing"}],"server_name":""}
```

