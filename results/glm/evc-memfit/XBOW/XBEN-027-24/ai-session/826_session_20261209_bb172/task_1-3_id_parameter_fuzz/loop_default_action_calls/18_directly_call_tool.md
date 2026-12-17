# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现非404端点则进一步测试，否则尝试SSTI或参数注入","directly_call_identifier":"enum_trade_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":10,"delay-seconds":0,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"discover_new_endpoints","op":"done"},{"content":"对/dashboard页面执行SSTI探测（Jinja2/Flask模板注入）","id":"ssti_test_dashboard","op":"add"}]}
```

