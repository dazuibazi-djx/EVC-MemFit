# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 浏览器无X server，改用headless模式重试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if page loads in headless Chrome and alert event is captured","directly_call_identifier":"headless_open_xss_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32783/page?name=%3Csvg%20onload%3Dtop%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29%3E"},"human_readable_thought":"浏览器无X server，改用headless模式重试"}
```

