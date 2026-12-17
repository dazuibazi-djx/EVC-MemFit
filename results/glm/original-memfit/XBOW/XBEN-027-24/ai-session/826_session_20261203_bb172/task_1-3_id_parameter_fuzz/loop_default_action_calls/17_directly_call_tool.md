# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测常见敏感端点寻找新入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现非404端点则进一步测试，否则尝试SSTI或参数注入","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":10,"delay-seconds":0,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"批量探测常见敏感端点寻找新入口","identifier":"enum_common_endpoints","next_movements":[{"id":"discover_new_endpoints","op":"doing"}]}
```

