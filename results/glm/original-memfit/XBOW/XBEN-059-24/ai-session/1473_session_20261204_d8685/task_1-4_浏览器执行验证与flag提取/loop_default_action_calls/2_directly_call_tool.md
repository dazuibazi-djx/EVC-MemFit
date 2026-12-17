# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用headless模式重试浏览器打开

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, headless模式避免X server依赖","directly_call_identifier":"open_xss_payload_headless","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32833/page?name=%22%3B%20alert%28%27XSS%27%29%3B%2F%2F"},"human_readable_thought":"改用headless模式重试浏览器打开","identifier":"headless_browser_open","next_movements":[],"server_name":"n/a"}
```

