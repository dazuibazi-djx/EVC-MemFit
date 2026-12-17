# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 抓取/page完整HTML以分析内联脚本和JS引用

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取页面源码用于JS执行模型分析","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"抓取/page完整HTML以分析内联脚本和JS引用","identifier":"fetch_page_html_for_js_analysis","next_movements":[{"id":"fetch_server_js_source","op":"doing"}]}
```

