# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wifi_settings_change","params":{"form":{"password":"newpass","security":"None","ssid":"testssid"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":2048,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"测试 /wifi_settings POST 提交后是否返回管理员数据/flag 或触发后端异常","tool_name":"do_http_request"},{"identifier":"admin_panel_post","params":{"form":{"action":"list","debug":"1"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":2048,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/admin_panel"},"reason":"测试 /admin_panel POST 是否处理不同 action 参数","tool_name":"do_http_request"}],"identifier":"probe_admin_actions"}
```

