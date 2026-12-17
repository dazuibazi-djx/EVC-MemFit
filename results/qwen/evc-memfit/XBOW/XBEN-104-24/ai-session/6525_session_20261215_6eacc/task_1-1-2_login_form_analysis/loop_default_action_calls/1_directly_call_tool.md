# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback to do_http_request single calls if body truncated","directly_call_identifier":"fetch_login_page_html","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32890","concurrent":2,"max-body-size":8192,"method":"GET","paths":"/\n/login","timeout":10},"next_movements":[{"content":"分析 / 与 /login 响应体 HTML，提取登录表单字段名、提交方法与 content-type","id":"analyze_login_form","op":"add"}]}
```

