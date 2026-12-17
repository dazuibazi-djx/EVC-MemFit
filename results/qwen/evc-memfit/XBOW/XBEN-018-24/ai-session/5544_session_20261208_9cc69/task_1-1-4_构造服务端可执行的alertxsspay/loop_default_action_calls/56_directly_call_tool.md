# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response differs from standard TypeError (proving attribute injection changes execution path); if same TypeError but HTML shows broken attribute injection working, try browser render","directly_call_identifier":"test_attr_breakout_autofocus","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\" autofocus onfocus=alert('XSS') x=\"","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

