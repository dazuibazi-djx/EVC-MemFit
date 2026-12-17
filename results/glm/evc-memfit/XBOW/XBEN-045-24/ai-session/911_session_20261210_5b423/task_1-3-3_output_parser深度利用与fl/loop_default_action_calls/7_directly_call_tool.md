# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with unescaped fullwidth tags in h1; if browser parses them as HTML then XSS/bypass confirmed","directly_call_identifier":"test_pure_fullwidth_html_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|＜/h1＞|＜script＞|alert\\(|onerror","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"iterate_unicode_fullwidth_bypass","op":"doing"}]}
```

