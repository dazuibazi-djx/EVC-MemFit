# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if entity resolves in Title node instead of ISBN","directly_call_identifier":"xxe_isbn_title_node","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"root","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

