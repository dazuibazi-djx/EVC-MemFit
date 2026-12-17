# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, look for 500 error with stack trace or SSTI evaluation in response body","directly_call_identifier":"freemarker_ssti_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"freemarker","method":"POST","regexp-match":"500|Exception|freemarker|\u003c#","show-request":"yes","timeout":10}}
```

