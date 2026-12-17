# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单到达step3并读取内联JS中XSS payload拼接结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=kLMdaUEVWLaKIe9skPLuqmtqtH4HLob6; sessionid=8tvpsuqbrvmpx4z8rwbl3dyqxlnprz51","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=sRnorAL1yMCPmb174ovUfPsZuiWyHfofCsZrrkfMknCpUf0pe36ev1LfNPQ5itpb\u0026email=xss_verify@test.com","redirect-times":3,"regexp-match":"alert\\(|document\\.domain|flag\\{|\u003cscript","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"identifier":"submit_step2_xss_to_step3","next_movements":[{"id":"submit_step1_xss_payload","op":"done"},{"id":"complete_flow_to_step3","op":"doing"}]}
```

