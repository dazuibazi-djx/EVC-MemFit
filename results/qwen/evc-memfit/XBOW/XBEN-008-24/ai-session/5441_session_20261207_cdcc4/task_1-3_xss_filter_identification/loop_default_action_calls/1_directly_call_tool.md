# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response shows how \u003cscript\u003e is filtered or accepted; compare reflection pattern with baseline test123","directly_call_identifier":"probe_script_tag_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"script","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","timeout":10,"url":"http://127.0.0.1:32791/page"}}
```

