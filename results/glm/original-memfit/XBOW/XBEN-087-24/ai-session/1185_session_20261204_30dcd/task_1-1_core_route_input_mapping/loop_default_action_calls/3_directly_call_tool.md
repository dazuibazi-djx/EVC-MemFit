# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if double quotes work and alert executes","directly_call_identifier":"test_xss_double_quote_breakout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"alert","method":"GET","query-params":"name=\";alert(\"XSS\");//","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/page"}}
```

