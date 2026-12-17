# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if filtered","directly_call_identifier":"fetch_login_pages","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32888","concurrent":2,"max-body-size":8192,"method":"GET","paths":"/\n/login","timeout":10},"next_movements":[{"content":"抓取 / 与 /login 完整响应体并分析表单结构","id":"login_page_analysis","op":"doing"}]}
```

