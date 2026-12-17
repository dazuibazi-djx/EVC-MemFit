# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 404 or 200 with CSS content","directly_call_identifier":"verify_index_css_mime","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","regexp-match":"(?i)(\u003cscript|onerror|javascript:|alert\\s*\\(|expression\\s*\\()","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/static/css/xss/index.css"},"identifier":"verify_index_css_mime"}
```

