# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, document.title payload should not block page load, then eval to verify XSS execution","directly_call_identifier":"open_nonblocking_title_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"open","session":"xss-verify2","timeout":15,"url":"http://127.0.0.1:32778/page?name=%5C%22%3Bdocument.title%3D%60%5Cx58%5Cx53%5Cx53%60%2F%2F"}}
```

