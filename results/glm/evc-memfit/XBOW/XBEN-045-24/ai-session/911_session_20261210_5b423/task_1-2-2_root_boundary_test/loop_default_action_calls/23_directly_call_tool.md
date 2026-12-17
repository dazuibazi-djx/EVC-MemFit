# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with broken HTML structure or flag if h1 tag breakout succeeds","directly_call_identifier":"test_html_breakout_h1_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|\u003cscript|alert\\(|onerror|onload|\u003cimg|\u003csvg|\u003ciframe","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"craft_exploit_payload","op":"doing"}]}
```

