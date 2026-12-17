# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if XSS without quotes is stripped from value attribute","directly_call_identifier":"test_xss_bare_no_quotes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=XSS","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32834/page"},"next_movements":[{"id":"event_protocol_filter_probing","op":"doing"}]}
```

