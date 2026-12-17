# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 先访问/profile建立session状态再导航到/gettheflag，可能flag需要/profile访问后的server-side session","directly_call_identifier":"browser_navigate_profile_then_gettheflag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":30,"url":"http://127.0.0.1:5003/profile"}}
```

