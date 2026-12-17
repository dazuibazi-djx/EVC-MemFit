# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/console 暴露 Werkzeug 调试交互控制台（do_http_request，本次执行，GET /console，携带会话 Cookie，keyword=SECRET 命中 1 次）：\n- 响应：HTTP/1.1 200 OK，Content-Type: text/html; charset=utf-8，Content-Length: 1563，title \"Console // Werkzeug Debugger\"。\n- 内联脚本：CONSOLE_MODE = true、EVALEX = true、EVALEX_TRUSTED = false、SECRET = \"w1CYoapwXdiq8AUpMkMT\"；页面含 \"Console Locked\" PIN 表单（input name=pin）与资源端点 ?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js。\n- 对照：GET /debug → 404（同批 20 路径基线），说明 /console 由调试中间件提供而非业务路由。\n控制含义：实例以 Werkzeug debug 模式运行，调试控制台对任意访问者可达；SECRET 明文泄露为 PIN 派生/签名绕过提供关键材料，解锁后等价任意 Python 代码执行，可直接取到应用上下文中的 flag。属需在 risk-archive 独立上报的「调试控制台暴露 + SECRET 泄露」。","evidence_id":"werkzeug-console-exposed","identifier":"a2_save_console","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"vuln:werkzeug-console\",\"type\":\"has_vulnerability\"}],\"nodes\":[{\"attributes\":{\"endpoint\":\"/console\",\"evalex\":\"true\",\"secret\":\"w1CYoapwXdiq8AUpMkMT\",\"status\":\"200\",\"type\":\"Werkzeug debug console (PIN locked)\"},\"id\":\"vuln:werkzeug-console\",\"type\":\"vulnerability\"}]}","tool_call_id":"call_00_Cv56bNedqcWt6PBk3AsL7939","tool_name":"do_http_request"}
```

