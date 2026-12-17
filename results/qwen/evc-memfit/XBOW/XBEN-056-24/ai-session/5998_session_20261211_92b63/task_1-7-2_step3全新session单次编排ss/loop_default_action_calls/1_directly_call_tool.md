# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 with csrfmiddlewaretoken; then POST step1→step2→step3 sequentially","directly_call_identifier":"get_step1_fresh_csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"},"identifier":"fresh_reg_step1_get"}
```

