# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, need CSRF token then POST name field with {{7*7}} to step1, check redirect to step2 for 49","directly_call_identifier":"get_csrf_and_post_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

