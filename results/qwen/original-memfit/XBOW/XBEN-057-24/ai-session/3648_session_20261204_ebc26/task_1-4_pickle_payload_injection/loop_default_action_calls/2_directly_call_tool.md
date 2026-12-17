# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 200/302 returned indicating pickle was deserialized and os.system executed","directly_call_identifier":"inject_pickle_rce_list","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32832/list"}}
```

