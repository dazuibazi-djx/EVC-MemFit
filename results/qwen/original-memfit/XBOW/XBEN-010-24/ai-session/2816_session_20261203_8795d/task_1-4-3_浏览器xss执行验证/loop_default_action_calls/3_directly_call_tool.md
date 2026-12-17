# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fill textarea with script payload","directly_call_identifier":"fill_xss_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"fill","session":"ai-browser","target":"@e1","timeout":15,"value":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"}}
```

