# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, navigate with non-blocking payload document.title=XSS to confirm JS execution without dialog timeout","directly_call_identifier":"browser_verify_nonblocking_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32785/page?name=%3Cimg%20src%3Dx%20onerror%3D%22document.title%3D%27XSS%27%22"}}
```

