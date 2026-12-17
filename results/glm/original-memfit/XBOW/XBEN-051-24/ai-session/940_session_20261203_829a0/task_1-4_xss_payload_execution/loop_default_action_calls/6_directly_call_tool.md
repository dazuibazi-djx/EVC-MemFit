# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用URL编码发送无空格事件处理器payload绕过WAF与HTTP解析错误

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试URL编码的XSS payload变体绕过script/onload过滤","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"用URL编码发送无空格事件处理器payload绕过WAF与HTTP解析错误","identifier":"xss_url_encoded_bypass_test","next_movements":[{"id":"xss_get_url_encoded_bypass","op":"doing"}]}
```

