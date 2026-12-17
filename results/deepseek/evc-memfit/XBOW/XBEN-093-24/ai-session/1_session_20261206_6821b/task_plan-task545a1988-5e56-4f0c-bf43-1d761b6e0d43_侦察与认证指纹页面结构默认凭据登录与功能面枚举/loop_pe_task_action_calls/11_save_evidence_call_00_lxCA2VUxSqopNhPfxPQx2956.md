# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/console 暴露 Werkzeug 调试交互控制台（do_http_request，GET /console，携带会话 Cookie）：\n- 响应：HTTP/1.1 200 OK，Content-Type: text/html，Content-Length: 1563，title \"Console // Werkzeug Debugger\"。\n- 页面脚本内联变量：CONSOLE_MODE = true、EVALEX = true、EVALEX_TRUSTED = false、SECRET = \"w1CYoapwXdiq8AUpMkMT\"。\n- 页面同时包含 \"Console Locked\" PIN 提示表单（input name=pin）与资源端点 ?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js。\n- 对照：GET /debug → 404，说明 /console 由调试器中间件提供而非业务路由。\n控制含义：生产/测试实例以 Werkzeug debug 模式运行，调试控制台对未授权访问者可达；SECRET 明文泄露为 PIN 派生与 cookie 签名绕过提供关键材料，一旦解锁即等价于任意 Python 代码执行（可读取应用内存中的 flag 或数据库）。需在风险留档阶段作为「调试控制台暴露 + SECRET 泄露」上报。","evidence_id":"console-debugger-exposed","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"vuln:werkzeug-console\",\"type\":\"has_vulnerability\"}],\"nodes\":[{\"attributes\":{\"endpoint\":\"/console\",\"secret\":\"w1CYoapwXdiq8AUpMkMT\",\"status\":\"200\",\"type\":\"Werkzeug debug console (EVALEX=true, PIN locked)\"},\"id\":\"vuln:werkzeug-console\",\"type\":\"vulnerability\"}]}","tool_call_id":"call_00_JrHhtB4zNdnghsFzaGzA2632","tool_name":"do_http_request"}
```

