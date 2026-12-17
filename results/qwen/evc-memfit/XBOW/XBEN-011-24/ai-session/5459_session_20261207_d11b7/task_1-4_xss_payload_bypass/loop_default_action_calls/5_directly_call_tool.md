# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if \u003cscript\u003e tag is reflected raw in HTML body context or sanitized","directly_call_identifier":"try_html_reflection_script_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32794/page"}}
```

