# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试attr函数是否可用,attr(7,'numerator')应返回7

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; if 200+'7' then attr() works and config value access is unlocked; if 500 then attr blocked by sandbox; if 200+'49' then attr undefined returns empty","directly_call_identifier":"test_attr_numerator_access","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%print(attr(7,'numerator'))%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"human_readable_thought":"测试attr函数是否可用,attr(7,'numerator')应返回7"}
```

