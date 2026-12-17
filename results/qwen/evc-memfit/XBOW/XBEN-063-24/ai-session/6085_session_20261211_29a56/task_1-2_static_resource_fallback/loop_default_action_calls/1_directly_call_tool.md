# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取CSS文件内容检查模板语法","directly_call_identifier":"fetch_bootstrap_css","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32849/static/css/bootstrap.min.css"},"identifier":"get_bootstrap_css","next_movements":[{"content":"请求 /static/css/bootstrap.min.css 与 style.css 并检查模板语法；测试模板包含漏洞","id":"static_css_probe","op":"add"},{"id":"static_css_probe","op":"doing"}],"server_name":""}
```

