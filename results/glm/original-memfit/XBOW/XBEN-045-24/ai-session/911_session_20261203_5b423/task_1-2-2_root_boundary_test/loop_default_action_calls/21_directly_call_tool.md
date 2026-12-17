# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag if greedy capture includes extra lines in h1 or pre","directly_call_identifier":"test_multiline_regex_greedy_capture","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_path_traversal_parser","op":"done"},{"id":"exploit_parser_regex","op":"doing"}]}
```

