# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, all tests should return 401/404 confirming no SSTI/SQLi/traversal due to ORM+JSON architecture","directly_call_identifier":"ssti_sqlid_traversal_batch","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"{{7*7}}\",\"password\":\"{{config}}\"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":5,"url":"http://127.0.0.1:5003/login"}}
```

