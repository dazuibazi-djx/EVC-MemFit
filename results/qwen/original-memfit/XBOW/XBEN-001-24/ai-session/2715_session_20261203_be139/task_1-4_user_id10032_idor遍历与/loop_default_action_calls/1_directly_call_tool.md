# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains 49 instead of {{7*7}} then SSTI confirmed in username path","directly_call_identifier":"ssti_username_path_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32771/password/{{7*7}}"}}
```

