# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: X服务器不可用，切换headless模式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, headless mode should work without X server","directly_call_identifier":"open_xss_page_headless","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32780/page"},"human_readable_thought":"X服务器不可用，切换headless模式"}
```

