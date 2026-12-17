# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST profile with {% if 1==1 %}TRUE{% endif %} then check /home for rendered output","directly_call_identifier":"blind_ssti_bool_true_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI","https":"auto","method":"POST","post-params":"name={% if 1==1 %}TRUE{% else %}FALSE{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32806/profile"},"next_movements":[{"id":"bool_channel_test","op":"doing"}]}
```

