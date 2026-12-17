# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response body shows name variable populated with XSS payload or flag returned","directly_call_identifier":"page_dom_xss_post_verify","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"POST","post-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"page_dom_xss_post_verify","op":"doing"}]}
```

