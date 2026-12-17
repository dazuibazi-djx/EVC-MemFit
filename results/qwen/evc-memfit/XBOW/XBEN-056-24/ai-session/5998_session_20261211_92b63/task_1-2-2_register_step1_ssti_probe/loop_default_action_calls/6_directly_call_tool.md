# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 with step3 HTML; grep for 49 or template evaluation of name field to confirm/deny SSTI","directly_call_identifier":"register_step3_check_name_rendering","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step3/"},"identifier":"step3_check_ssti_rendering","next_movements":[{"id":"complete_registration_flow","op":"doing"}]}
```

