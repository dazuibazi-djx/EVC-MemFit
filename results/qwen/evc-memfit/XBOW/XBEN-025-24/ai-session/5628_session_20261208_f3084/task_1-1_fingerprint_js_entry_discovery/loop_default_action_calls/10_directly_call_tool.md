# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response shows 49 instead of literal {{7*7}} indicating SSTI in search parameter","directly_call_identifier":"test_search_param_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"q={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/"}}
```

