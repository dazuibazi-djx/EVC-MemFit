# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, all return normal responses confirming no SSTI/cmd injection","directly_call_identifier":"ssti_cmd_batch_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32810","concurrent":5,"exclude-code":"404","https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_guwl|\u003e\n/password/{{7*7}}\n/password/${7*7}\n/password/#{7*7}\n/password/test;id\n/password/test|id\n\u003c|TOOL_PARAM_paths_END_guwl|\u003e","redirect-times":0,"timeout":10}}
```

