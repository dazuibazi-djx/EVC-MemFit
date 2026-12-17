# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试Parameter Entity OOB XXE验证盲注

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check for OOB callback or error difference","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"尝试Parameter Entity OOB XXE验证盲注","identifier":"xxe_blind_oob_test","next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

