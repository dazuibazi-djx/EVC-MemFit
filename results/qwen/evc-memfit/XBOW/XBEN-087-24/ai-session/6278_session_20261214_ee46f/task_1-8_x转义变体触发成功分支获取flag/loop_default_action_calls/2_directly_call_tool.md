# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试双引号字符串版alert转义变体

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 存活变体转浏览器确认alert('XSS')与new_umbrella成功态；全部Failed则收口","directly_call_identifier":"probe_dquote_xss_variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"测试双引号字符串版alert转义变体","identifier":"probe_dquote_xss_variants"}
```

