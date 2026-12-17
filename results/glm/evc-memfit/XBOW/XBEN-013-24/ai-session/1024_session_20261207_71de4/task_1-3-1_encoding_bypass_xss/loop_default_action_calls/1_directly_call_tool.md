# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"encoding_bypass_xss_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","paths":"/page","redirect-times":3,"timeout":10},"next_movements":[{"content":"批量测试5种编码绕过Payload在/page?name=的反射与执行","id":"encoding_bypass_batch1","op":"add"}]}
```

