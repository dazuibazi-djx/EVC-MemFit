# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when headless browser renders entity-decoded img tag and we capture alert/window state showing whether alert('XSS') fired without TypeError","directly_call_identifier":"headless_open_entity_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":20,"url":"http://127.0.0.1:32801/page?name=%26%2360%3Bimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)%26%2362%3B"},"next_movements":[{"id":"browser_verify_entity_payload","op":"doing"}],"server_name":""}
```

