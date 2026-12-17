# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, extract forms/inputs/links from HTML","directly_call_identifier":"root_page_source_analysis","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"form","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/"},"next_movements":[{"content":"解析首页HTML提取所有交互入口","id":"root_html_parse","op":"add"},{"content":"对发现的输入点执行注入与XSS测试","id":"root_inject_xss_test","op":"add"}]}
```

