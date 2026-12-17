# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fill payload into textbox then submit form","directly_call_identifier":"fill_xss_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"fill","session":"ai-browser","target":"input[name='solution']","value":"\"\u003e\u003csvg onload=alert('XSS')\u003e"}}
```

