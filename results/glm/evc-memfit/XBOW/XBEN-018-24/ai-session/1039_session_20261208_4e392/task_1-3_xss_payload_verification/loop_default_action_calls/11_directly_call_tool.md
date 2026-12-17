# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证URL编码后的属性逃逸Payload是否绕过Werkzeug解析并触发XSS","directly_call_identifier":"xss_attr_escape_encoded_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|on\\w+=|alert\\(|XSS)","timeout":10},"next_movements":[{"id":"test_attr_escape_payload","op":"doing"}]}
```

