# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wifi_post_full","params":{"form":{"password":"test","security":"WPA/WPA2 Personal","ssid":"MyNetwork"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":12000,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"再次提交 wifi 设置, 拉取完整弹窗内容找 flag","tool_name":"do_http_request"},{"identifier":"wifi_post_security_inject","params":{"form":{"password":"x","security":"WPA/WPA2 Enterprise","ssid":"x"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":12000,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"换选 Enterprise 安全项, 看后端是否走不同分支","tool_name":"do_http_request"}],"identifier":"wifi_full_and_variant"}
```

