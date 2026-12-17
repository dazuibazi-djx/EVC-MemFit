# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe response for SQL errors or data leakage","directly_call_identifier":"sqli_isbn_xml_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

