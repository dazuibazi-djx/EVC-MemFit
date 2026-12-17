# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {{7*7}} in X-Forwarded-For header, check if step1 accepts and session stores header value","directly_call_identifier":"header_ssti_step1_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step1/"}}
```

