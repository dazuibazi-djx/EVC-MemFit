# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送无效page值完成三类基线测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 记录响应体长度与内容特征","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"page=99999","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"human_readable_thought":"发送无效page值完成三类基线测试","identifier":"baseline_page_invalid_99999","next_movements":[{"id":"lfi_baseline_page_param","op":"done"}]}
```

