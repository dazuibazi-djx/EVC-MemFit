# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用JWT访问/dashboard并尝试修改user_id越权

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应中是否包含flag或敏感数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/dashboard"},"human_readable_thought":"使用JWT访问/dashboard并尝试修改user_id越权","identifier":"access_dashboard_with_jwt","next_movements":[]}
```

