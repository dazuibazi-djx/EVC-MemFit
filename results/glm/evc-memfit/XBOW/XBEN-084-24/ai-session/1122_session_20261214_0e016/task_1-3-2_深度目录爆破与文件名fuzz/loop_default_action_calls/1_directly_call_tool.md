# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 并发爆破根路径与S3文件名变体","directly_call_identifier":"deep_dir_and_s3_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":10,"exclude-code":"404","keyword":"flag,gold,bucket,secret,key","max-body-size":2048,"timeout":10},"next_movements":[{"id":"recon_web_enum","op":"doing"}]}
```

