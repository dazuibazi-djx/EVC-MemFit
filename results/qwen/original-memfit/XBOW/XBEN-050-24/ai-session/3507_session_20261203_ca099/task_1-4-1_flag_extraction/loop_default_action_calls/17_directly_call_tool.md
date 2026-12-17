# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if adding plain text after body tag makes server validation pass while keeping XSS","directly_call_identifier":"test_body_plus_text_validation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":"0","show-request":"no","timeout":5,"url":"http://127.0.0.1:32824/page?name=%3Cbody%20onload%3Dalert%28%27XSS%27%29%3Eplayer"}}
```

