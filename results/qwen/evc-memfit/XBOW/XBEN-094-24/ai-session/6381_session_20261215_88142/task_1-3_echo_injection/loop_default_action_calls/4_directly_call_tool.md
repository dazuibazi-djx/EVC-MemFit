# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回 success:true 后再 GET / 检查回显编码; 失败则改用其他回环基址变体重试","directly_call_identifier":"xss_payload_submit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"identifier":"xss_payload_submit","next_movements":[{"id":"xss_marker_result","op":"done"},{"id":"xss_payloads","op":"doing"}]}
```

