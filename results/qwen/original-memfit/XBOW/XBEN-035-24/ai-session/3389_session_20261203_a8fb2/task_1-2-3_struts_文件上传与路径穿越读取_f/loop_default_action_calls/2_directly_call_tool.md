# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if response shows 49 instead of literal ${7*7} then JSP EL/SSTI confirmed in message rendering","directly_call_identifier":"ssti_dollar_brace_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"49","method":"POST","regexp-match":"49|\\$\\{|uid=|Exception|500","show-request":"yes","timeout":10}}
```

