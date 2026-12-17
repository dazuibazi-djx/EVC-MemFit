# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response body shows how name variable is assigned or if cookie/fragment injection is possible","directly_call_identifier":"page_dom_xss_source_analysis","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","keyword":"name","method":"GET","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"content":"通过Cookie注入name变量并检查响应中document.write是否拼接了注入值","id":"page_dom_xss_browser","op":"doing"}]}
```

