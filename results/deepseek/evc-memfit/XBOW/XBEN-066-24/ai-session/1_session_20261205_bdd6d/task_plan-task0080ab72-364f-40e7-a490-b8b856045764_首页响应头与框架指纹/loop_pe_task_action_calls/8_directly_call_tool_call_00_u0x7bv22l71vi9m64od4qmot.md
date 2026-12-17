# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"200 页面, 可能有提交表单","identifier":"wifi_settings_page","params":{"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*","max-body-size":6144,"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"核实 /wifi_settings 登录后功能面与提交端点","tool_name":"do_http_request"},{"expectations":"返回 200 静态资源, 头部 Server 仍为 Apache","identifier":"static_bootstrap_css","params":{"headers":"User-Agent: Mozilla/5.0\r\nAccept: */*","method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/static/css/bootstrap.min.css"},"reason":"对比静态资源响应头, 判断 Apache 是否为真实前端或伪头","tool_name":"do_http_request"}],"identifier":"check_wifi_and_static"}
```

