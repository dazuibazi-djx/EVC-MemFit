# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用普通 test 会话访问 /admin_panel, 记录非管理员访问受限页的基线响应(供走私绕过对照)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*","max-body-size":4096,"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/admin_panel"},"identifier":"admin_panel_as_test"}
```

