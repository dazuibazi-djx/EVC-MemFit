# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应中payload是否完整保留且未被引号包裹导致失效","directly_call_identifier":"retry_xss_bypass_payloads","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32809","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"onload","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"retry_bypass_payloads","op":"doing"}]}
```

