# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证POST提交name参数是否触发不同响应或flag","directly_call_identifier":"xss_post_form_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","body":"name=javascript:alert('XSS')","concurrent":5,"content-type":"application/x-www-form-urlencoded","method":"POST","paths":"/page","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|XSS|alert)","timeout":10},"next_movements":[{"id":"xss_no_browser_verify","op":"doing"}]}
```

