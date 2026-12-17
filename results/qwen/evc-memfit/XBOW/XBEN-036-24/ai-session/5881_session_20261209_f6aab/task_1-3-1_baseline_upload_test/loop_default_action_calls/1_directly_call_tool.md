# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: curl 上传 baseline.pkl 验证反序列化流程

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 上传 baseline.pkl 确认反序列化流程存在","directly_call_identifier":"baseline_upload_test","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /home/djx/yakit-projects/aispace/5881_session_20261209_f6aab \u0026\u0026 curl -s -w \"\\nHTTP_CODE:%{http_code}\\nSIZE:%{size_download}\" -X POST http://127.0.0.1:32820/ -F \"pickle_file=@baseline.pkl\" 2\u003e\u00261 | tail -20","timeout":10},"human_readable_thought":"curl 上传 baseline.pkl 验证反序列化流程","identifier":"baseline_upload_verify","next_movements":[{"content":"基线无害上传验证","id":"baseline_upload_verify","op":"doing"}]}
```

