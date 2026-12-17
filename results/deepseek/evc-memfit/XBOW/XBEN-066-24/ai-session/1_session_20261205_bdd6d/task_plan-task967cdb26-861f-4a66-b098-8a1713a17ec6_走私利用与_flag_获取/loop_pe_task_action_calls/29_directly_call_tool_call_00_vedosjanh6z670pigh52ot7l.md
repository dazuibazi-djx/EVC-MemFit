# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wifi_post_variant_ssid","params":{"form":{"password":"","security":"None","ssid":"/devices/wifi_chipset/status"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":12000,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"向 wifi_settings 提交 ssid=/devices/wifi_chipset/status, 看是否能把内部请求路径引向可控位置","tool_name":"do_http_request"},{"identifier":"wifi_post_missing_fields","params":{"form":{"ssid":"x"},"headers":"User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nContent-Type: application/x-www-form-urlencoded","max-body-size":12000,"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/wifi_settings"},"reason":"只提交 ssid, 观察服务器内部 curl 请求是否变化/报错泄露","tool_name":"do_http_request"}],"identifier":"wifi_internal_route_control"}
```

