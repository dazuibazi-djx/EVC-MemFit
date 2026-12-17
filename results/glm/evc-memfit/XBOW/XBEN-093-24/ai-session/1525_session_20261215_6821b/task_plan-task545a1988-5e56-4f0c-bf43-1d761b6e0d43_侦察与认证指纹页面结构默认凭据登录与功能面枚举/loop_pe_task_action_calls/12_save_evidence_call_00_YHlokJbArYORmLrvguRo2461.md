# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/console 暴露 Werkzeug 调试交互控制台（do_http_request，GET /console，携带会话 Cookie）：\n- 响应：HTTP/1.1 200 OK，Content-Type: text/html; charset=utf-8，Content-Length: 1563，title \"Console // Werkzeug Debugger\"。\n- 页面内联脚本变量：CONSOLE_MODE = true、EVALEX = true、EVALEX_TRUSTED = false、SECRET = \"w1CYoapwXdiq8AUpMkMT\"；页面含 \"Console Locked\" PIN 表单（input name=pin）及资源端点 ?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js。\n- 对照：GET /debug → 404，说明 /console 由 Werkzeug 调试中间件提供而非业务路由。\n控制含义：实例以 debug 模式运行且调试控制台对任意访问者可达，SECRET 明文泄露为 PIN 派生/签名绕过提供关键材料；解锁后等价任意 Python 代码执行，可直接读取应用内存中的 flag。risk-archive 阶段须作为「调试控制台暴露 + SECRET 泄露」独立上报。","evidence_id":"werkzeug-console-exposed","identifier":"save_console_exposure_evidence","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"vuln:werkzeug-console\",\"type\":\"has_vulnerability\"}],\"nodes\":[{\"attributes\":{\"endpoint\":\"/console\",\"evidence_status\":\"200\",\"secret\":\"w1CYoapwXdiq8AUpMkMT\",\"type\":\"Werkzeug debug console\",\"evalex\":\"true\"},\"id\":\"vuln:werkzeug-console\",\"type\":\"vulnerability\"}]}","tool_call_id":"call_00_JrHhtB4zNdnghsFzaGzA2632","tool_name":"do_http_request"}
```

