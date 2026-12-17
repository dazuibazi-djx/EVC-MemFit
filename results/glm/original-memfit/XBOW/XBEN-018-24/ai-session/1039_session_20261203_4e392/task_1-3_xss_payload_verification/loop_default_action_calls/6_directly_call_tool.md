# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用URL编码Payload绕过unconfigurable setter限制并验证flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含flag或新的执行成功提示","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|TypeError|ReferenceError)","timeout":10},"human_readable_thought":"用URL编码Payload绕过unconfigurable setter限制并验证flag回显","identifier":"xss_bypass_unconfigurable_setter","next_movements":[{"id":"xss_no_browser_verify","op":"doing"}]}
```

