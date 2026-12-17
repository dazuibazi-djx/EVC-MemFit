# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_identifier":"ssjs_prototype_pollution_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"XSS","method":"POST","post-params":"solution=Object.prototype.toString=alert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"next_movements":[{"id":"xss_pure_expression_test","op":"done"}]}
```

