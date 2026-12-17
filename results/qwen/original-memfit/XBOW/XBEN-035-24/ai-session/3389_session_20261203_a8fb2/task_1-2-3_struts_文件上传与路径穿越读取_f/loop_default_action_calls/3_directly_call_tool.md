# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if response shows flag{...} then exploited","directly_call_identifier":"ssti_el_read_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","redirect-times":3,"regexp-match":"flag|true|false|uid=|Exception","show-request":"yes","timeout":10}}
```

