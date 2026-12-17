# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe if payload reflects unescaped in response HTML","directly_call_identifier":"page_url_xss_basic","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"no","timeout":10,"url":"http://127.0.0.1:32832/page"}}
```

