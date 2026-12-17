# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量测试非details标签XSS向量寻找可回显payload","directly_call_identifier":"retry_alternative_xss_vectors_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787/page","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"retry_xss_with_alternative_payloads","op":"doing"}]}
```

