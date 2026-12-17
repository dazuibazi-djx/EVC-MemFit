# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with unescaped HTML or flag if double encoding bypasses strip filter","directly_call_identifier":"test_double_encoding_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|\u003cscript|alert\\(|onerror|\u0026lt;|\u0026#|\u003c/h1\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"craft_exploit_payload","op":"doing"}]}
```

