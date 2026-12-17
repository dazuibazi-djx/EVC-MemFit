# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, response contains 49 confirms Twig SSTI","directly_call_identifier":"ssti_twig_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name={{7*7}}","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:8080/"},"next_movements":[{"content":"发送{{7*7}}确认Twig SSTI执行能力","id":"ssti_twig_7x7_verify","op":"doing"}]}
```

