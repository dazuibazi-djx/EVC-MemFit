# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证4级遍历能否读取文本文件内容，重点观察/etc/passwd和access.log是否返回非5326非0字节响应","directly_call_identifier":"indirect_lfi_text_file_read","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32835","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10}}
```

