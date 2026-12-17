# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, 若全部回 Failed! 则改用 use_browser 验证实体解码 payload","directly_call_identifier":"batch_bypass_variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32863","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"identifier":"batch_bypass_variants","next_movements":[{"content":"重发批量绕过变体请求（修复上一轮 paths 换行丢失导致的 404），筛选服务端不返回 Failed! 的 payload","id":"test_payloads_browser","op":"doing"}]}
```

