# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 前两个RCE链失败，换用lipsum.__globals__链访问os模块

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response for flag content","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32855/submit"},"human_readable_thought":"前两个RCE链失败，换用lipsum.__globals__链访问os模块","identifier":"ssti_rce_lipsum_chain"}
```

