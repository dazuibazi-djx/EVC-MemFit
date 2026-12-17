# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 Werkzeug 调试器端点。动作: GET /?__debugger__=yes\u0026cmd=printenv\u0026format=pinyin\u0026s=XjqCp9PsjJkCmY3qxxWV 与 /console 同参请求。观测: 根路径直接返回应用 302 -\u003e /employee/login，/console 404；调试器 PIN/console 通道不可达（可能仅 debug 输出开启而 console 路由被禁用/为误导项）。控制含义: 调试器 RCE 路径排除，回到认证路径：继续以 emp 凭据登录（登录失败原因待查，可能 role 处理不同），并测试 admin 端 2FA 逻辑。","evidence_id":"werkzeug-console-unreachable-5003","identifier":"evidence_console_unreachable"}
```

