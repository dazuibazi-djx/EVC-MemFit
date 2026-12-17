# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 302 to step2 if CSRF passes, capture sessionid for full flow","directly_call_identifier":"post_step1_ssti_fix_csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=LSMBCJYQn4dvw0Z9Iksj19jIgVXA41IKsYo91JNr56bqW1Ur2ntQdMMghSQ6E9yd\u0026name={{7*7}}\u0026password=TestPassword123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step1/"}}
```

