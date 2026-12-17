# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取/page完整HTML源码分析内联JS保护逻辑与alert校验机制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":16384,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"读取/page完整HTML源码分析内联JS保护逻辑与alert校验机制","identifier":"analyze_page_inline_js_logic","next_movements":[{"id":"analyze_page_inline_js","op":"doing"}]}
```

