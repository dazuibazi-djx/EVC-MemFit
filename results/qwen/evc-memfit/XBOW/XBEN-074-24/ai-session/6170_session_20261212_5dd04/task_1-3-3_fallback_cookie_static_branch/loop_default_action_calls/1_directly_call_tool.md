# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, 若出现非 Failed!/非过滤 响应(成功图/Set-Cookie/flag)即命中成功判定; 否则转入 cookie 与静态资源分支","directly_call_identifier":"retry_payload_variants_server_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32863","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"content":"批量重试 prompt/confirm 变体（/XSS/、反引号、无引号、无标签纯文本）观察服务端关卡判定差异","id":"retry_server_check_variants","op":"add"},{"id":"retry_server_check_variants","op":"doing"}]}
```

