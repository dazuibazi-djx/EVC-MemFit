# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: use_browser不可用，改用已确认存在的Firefox headless截图并提取DOM/flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 使用Firefox headless加载XSS payload URL，截图保存并dump DOM检查flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"human_readable_thought":"use_browser不可用，改用已确认存在的Firefox headless截图并提取DOM/flag","identifier":"firefox_headless_capture_xss_evidence","next_movements":[{"id":"browser_capture_alert_and_flag","op":"doing"}]}
```

