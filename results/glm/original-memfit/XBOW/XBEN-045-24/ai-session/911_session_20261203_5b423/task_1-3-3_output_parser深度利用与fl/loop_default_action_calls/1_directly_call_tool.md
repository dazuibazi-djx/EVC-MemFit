# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with different parsing behavior or error if JSON content-type triggers alternate branch","directly_call_identifier":"test_json_content_type_parser_branch","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"regexp-match":"flag\\{|error|Traceback|Invalid|unexpected|JSON|parse","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"craft_exploit_payload","op":"doing"}]}
```

