# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with reflected payload in HTML body","directly_call_identifier":"verify_script_payload_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","regexp-match":"(?i)(\u003cscript|alert|TypeError|unconfigurable|flag\\{|CTF)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/page"},"next_movements":[{"content":"使用HTTP请求验证script标签payload反射与alert劫持证据","id":"browser_xss_alert_bypass","op":"doing"}]}
```

