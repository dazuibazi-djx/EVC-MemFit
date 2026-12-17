# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Firefox headless --screenshot验证<style>标签XSS执行效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 截图保存后分析页面渲染状态确认XSS是否触发","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"human_readable_thought":"使用Firefox headless --screenshot验证\u003cstyle\u003e标签XSS执行效果","identifier":"firefox_screenshot_xss_verify","next_movements":[{"id":"firefox_screenshot_js_inject_verify","op":"doing"}]}
```

