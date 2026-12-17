# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 'forbidden characters' then _ is blocked (explains SECRET_KEY/attr block); if 'not a number' then _ passes and attr itself is the blocked keyword","directly_call_identifier":"probe_underscore_alone","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%print('a_b')%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

