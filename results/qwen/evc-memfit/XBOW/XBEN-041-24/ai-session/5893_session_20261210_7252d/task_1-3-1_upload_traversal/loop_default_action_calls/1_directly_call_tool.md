# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试upload目录与file参数穿越读取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, expect passwd/env/base64/flag diff if traversal works","directly_call_identifier":"upload_traversal_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","next_movements":[],"redirect-times":3,"regexp-match":"root:x:0:0|FLAG=|PATH=|HOME=|BASE64|uid=","timeout":10},"human_readable_thought":"批量测试upload目录与file参数穿越读取","identifier":"upload_traversal_probe"}
```

