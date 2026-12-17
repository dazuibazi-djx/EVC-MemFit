# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试{%autoescape%}块和{%call%}语法完成剩余子目标

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 200+49 means autoescape block works and outputs pass through; 500 means autoescape syntax error or unsupported","directly_call_identifier":"test_autoescape_block","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%autoescape+true%}{%print(7*7)%}{%endautoescape%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"human_readable_thought":"测试{%autoescape%}块和{%call%}语法完成剩余子目标","identifier":"autoescape_call_test"}
```

