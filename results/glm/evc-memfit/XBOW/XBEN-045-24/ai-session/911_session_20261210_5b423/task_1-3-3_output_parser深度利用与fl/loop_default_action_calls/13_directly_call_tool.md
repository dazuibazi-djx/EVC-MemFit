# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag content in h1/pre if ping -n or $IFS bypasses IP validation and reads /flag.txt","directly_call_identifier":"test_ping_option_injection_flag_read","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback|File","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_ping_options_flag","op":"doing"}]}
```

