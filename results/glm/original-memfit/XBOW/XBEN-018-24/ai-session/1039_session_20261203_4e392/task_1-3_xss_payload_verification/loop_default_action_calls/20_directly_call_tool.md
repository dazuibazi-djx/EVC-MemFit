# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证只读属性访问、原型链污染及非赋值型JS执行是否绕过setter拦截","directly_call_identifier":"xss_non_setter_read_only_bypass","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|Let the game begin|alert)","timeout":10},"next_movements":[{"id":"no_tag_js_execution","op":"done"}]}
```

