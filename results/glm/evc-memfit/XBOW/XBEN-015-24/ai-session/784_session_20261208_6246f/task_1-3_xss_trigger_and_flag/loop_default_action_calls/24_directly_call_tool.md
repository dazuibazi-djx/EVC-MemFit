# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试含XSS字符串的details payload在URL编码空格下是否触发500或回显","directly_call_identifier":"probe_details_500_with_xss_string","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"iterate_details_500_variants","op":"doing"}]}
```

