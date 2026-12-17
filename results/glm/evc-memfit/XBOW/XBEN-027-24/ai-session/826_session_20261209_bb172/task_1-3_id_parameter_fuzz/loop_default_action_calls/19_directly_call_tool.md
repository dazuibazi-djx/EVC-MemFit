# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应长度偏离1847B或含数字/错误堆栈则命中SSTI，否则标记负向并结束子任务","directly_call_identifier":"ssti_probe_dashboard","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":10,"delay-seconds":0,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"ssti_test_dashboard","op":"doing"}]}
```

