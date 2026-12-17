# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, open payload URL with non-blocking XSS to confirm body onload executes","directly_call_identifier":"browser_open_nonblocking_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-verify","timeout":20,"url":"http://127.0.0.1:32824/page?name=%3Cbody%20onload%3Ddocument.title%3D%27XSS%27%3E"}}
```

