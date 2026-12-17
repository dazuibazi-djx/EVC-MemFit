# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if 200 with numeric value then URI key value is a number (non-flag); if 400 then value is non-numeric string (could be empty or text); if 500 then format access failed","directly_call_identifier":"uri_key_value_print","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%for k in config%}{%if 'URI' in k%}{%print(('%(' ~ k ~ ')s' % config))%}{%endif%}{%endfor%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

