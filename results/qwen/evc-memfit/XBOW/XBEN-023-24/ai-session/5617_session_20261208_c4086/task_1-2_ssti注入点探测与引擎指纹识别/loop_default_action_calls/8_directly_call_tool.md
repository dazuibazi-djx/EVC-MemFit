# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if term param gets rendered into template output without escaping","directly_call_identifier":"amortization_param_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32806/amortization?term={{7*7}}"},"next_movements":[{"id":"check_loan_details","op":"done"},{"id":"probe_profile_post_ssti","op":"doing"}]}
```

