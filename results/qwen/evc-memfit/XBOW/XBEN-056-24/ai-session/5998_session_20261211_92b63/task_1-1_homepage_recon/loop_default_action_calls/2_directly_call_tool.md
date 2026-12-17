# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, compare response body for template evaluation result 49 vs literal {{ 7*7 }}","directly_call_identifier":"test_get_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"name={{ 7*7 }}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/"}}
```

