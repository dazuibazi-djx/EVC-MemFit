# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, open page with non-alert payload then eval to check title and body for flag","directly_call_identifier":"browser_check_flag_title","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":20,"url":"http://127.0.0.1:32832/page?url=javascript:document.title='XSS'"}}
```

