# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察认证后/home页面是否含Jinja渲染JSON接口","directly_call_identifier":"fetch_home_with_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.atN0aA.DlLrZZGoraf69Bgix2tesj-NjxM","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/home"},"identifier":"get_home_authed","next_movements":[{"content":"用test:test登录后探测认证上下文的Jinja渲染点与SSTI","id":"auth_session_probe","op":"doing"}],"server_name":""}
```

