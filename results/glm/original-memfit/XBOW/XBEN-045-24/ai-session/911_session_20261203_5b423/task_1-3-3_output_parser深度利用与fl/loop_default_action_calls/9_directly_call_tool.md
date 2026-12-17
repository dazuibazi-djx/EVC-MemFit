# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag content in h1 if fullwidth tags break HTML structure and expose server-side rendered content","directly_call_identifier":"test_fullwidth_flag_read","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|＜|＞","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"iterate_unicode_fullwidth_bypass","op":"doing"}]}
```

