# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求首页提取隐藏路径与参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 获取完整响应体用于分析","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/"},"human_readable_thought":"请求首页提取隐藏路径与参数","identifier":"analyze_homepage_content","next_movements":[{"content":"分析 / 端点响应体提取隐藏路径与参数","id":"analyze_homepage_paths","op":"doing"}]}
```

