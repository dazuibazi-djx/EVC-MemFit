# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect to see if script tag is stripped or encoded in response","directly_call_identifier":"xss_script_tag_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"POST","post-params":"solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e","timeout":10,"url":"http://127.0.0.1:32856/page"}}
```

