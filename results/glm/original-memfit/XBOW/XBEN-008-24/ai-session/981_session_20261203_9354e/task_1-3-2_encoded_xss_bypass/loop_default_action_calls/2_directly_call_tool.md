# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"waf_bypass_round2","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32815","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"alert","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"content":"测试更多WAF绕过变体：双URL编码、Unicode、无script标签事件处理器","id":"xss_payload_verify","op":"doing"}]}
```

