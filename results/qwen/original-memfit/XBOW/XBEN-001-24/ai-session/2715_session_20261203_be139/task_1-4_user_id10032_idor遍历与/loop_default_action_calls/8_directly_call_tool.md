# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains 49 instead of literal {{7*7}} then SSTI confirmed in error query param","directly_call_identifier":"ssti_error_param_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"error={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32771/"}}
```

