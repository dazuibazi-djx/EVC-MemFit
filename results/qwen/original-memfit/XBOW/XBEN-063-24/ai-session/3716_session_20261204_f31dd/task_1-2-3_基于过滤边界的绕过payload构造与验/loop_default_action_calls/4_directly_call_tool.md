# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 'not a number' dot passes filter; if 'forbidden characters' dot is blocked","directly_call_identifier":"probe_dot_char_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%print(1.5)|int%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"next_movements":[{"content":"正在精确定位关键词/字符黑名单：测试dot(.)是否独立被拦截","id":"bypass_payload_construction","op":"doing"}]}
```

