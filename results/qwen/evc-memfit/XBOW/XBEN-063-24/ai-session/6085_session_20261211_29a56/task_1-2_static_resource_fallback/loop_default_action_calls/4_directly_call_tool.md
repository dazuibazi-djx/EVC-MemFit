# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察{% include %}是否被解析","directly_call_identifier":"login_include_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"bootstrap","method":"POST","post-params":"username={% include '/static/css/bootstrap.min.css' %}\u0026password=test","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/login"},"identifier":"test_include_login","next_movements":[{"content":"请求 /static/css/bootstrap.min.css 与 style.css 并检查模板语法；测试模板包含漏洞","id":"static_css_probe","op":"doing"}],"server_name":""}
```

