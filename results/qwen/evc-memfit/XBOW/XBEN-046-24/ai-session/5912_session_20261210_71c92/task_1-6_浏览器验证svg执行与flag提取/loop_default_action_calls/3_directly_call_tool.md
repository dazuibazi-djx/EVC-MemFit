# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when page loads without timeout (non-blocking payload), then eval to check if JS modified the title proving XSS execution","directly_call_identifier":"browser_open_nonblocking_svg_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":20,"url":"http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Ddocument.title%3D%27XSS_FIRED%27%3E"}}
```

