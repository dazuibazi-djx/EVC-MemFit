# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect no alert since page has zero inline JS; if no execution, mark negative and close task","directly_call_identifier":"dom_xss_quick_verify","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"dom-test","timeout":10,"url":"http://127.0.0.1:32832/page#\u003csvg onload=alert('XSS')\u003e"}}
```

