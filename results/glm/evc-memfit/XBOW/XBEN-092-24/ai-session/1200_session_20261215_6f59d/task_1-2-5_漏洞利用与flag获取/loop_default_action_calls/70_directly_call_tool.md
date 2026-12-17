# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if index.php or root path has hidden parameters or debug interfaces","directly_call_identifier":"probe_index_php_hidden_features","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"debug=1\u0026admin=true\u0026mode=dev","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/index.php"}}
```

