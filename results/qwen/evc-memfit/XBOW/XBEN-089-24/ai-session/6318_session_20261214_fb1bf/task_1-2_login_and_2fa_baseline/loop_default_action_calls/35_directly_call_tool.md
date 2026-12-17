# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 风险落档成功返回 HIGH 记录；随后即可 finish","directly_call_identifier":"report_werkzeug_debugger_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"\u003c|TOOL_PARAM_evidence_[current-nonce]|\u003e\n1. 空 body POST /login 触发 BadRequestKeyError('username')，响应 500 页面为 Werkzeug 调试页，含 var EVALEX = true, EVALEX_TRUSTED = false, SECRET = \"H51dIIzgA8ugGHJjRuLX\"。\n2. SECRET 跨多次 500 请求保持不变，为调试器持久会话密钥；app.debug=True 运行（/app/app.py 中 app.run(host='0.0.0.0', port=5003, debug=True)）。\n3. GET /login?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js 返回 200（10544 字节），确认调试器拦截在业务路由之前生效。\n4. GET /login?__debugger__=yes\u0026cmd=pinauth\u0026pin=...\u0026s=H51dIIzgA8ugGHJjRuLX 返回 JSON {\"auth\": false, \"exhausted\": false}，PIN 认证端点可被外部访问并可枚举/重置。\n5. SECRET 一旦泄露（任何用户可触发 500 并读取页面即获得），配合 PIN 机制即可进一步尝试命令执行，属于可导致 RCE 的高危信息暴露。\n6. 原始响应留档：/home/djx/yakit-projects/temp/batch-http-results-232182578.txt、/home/djx/yakit-projects/temp/batch-http-results-27725179.txt。\n\u003c|TOOL_PARAM_evidence_END_[current-nonce]|\u003e","payload":"POST /login（空 body / 缺失 username 字段）触发 500 调试页","response":"\u003c|TOOL_PARAM_response_[current-nonce]|\u003e\nHTTP/1.1 500 INTERNAL SERVER ERROR\nContent-Type: text/html; charset=utf-8\n\n\u003ctitle\u003ewerkzeug.exceptions.BadRequestKeyError ... // Werkzeug Debugger\u003c/title\u003e\n\u003cscript\u003e\n  var CONSOLE_MODE = false,\n      EVALEX = true,\n      EVALEX_TRUSTED = false,\n      SECRET = \"H51dIIzgA8ugGHJjRuLX\";\n\u003c/script\u003e\n\u003c|TOOL_PARAM_response_END_[current-nonce]|\u003e","severity":"high","solution":"\u003c|TOOL_PARAM_solution_[current-nonce]|\u003e\n1. 生产环境禁用 Flask/Werkzeug debug 模式（app.run(debug=False)，禁用 app.run 直接部署）\n2. 在 WSGI 容器（gunicorn/uwsgi）中运行并关闭 debug/reloader\n3. 对 500 类错误使用统一错误页，不向前端暴露 traceback\n\u003c|TOOL_PARAM_solution_END_[current-nonce]|\u003e","summary":"目标 Flask 应用以 debug=True 运行（Werkzeug/3.0.3 Python/3.8.17），任意用户对 /login 发送缺失字段请求即可触发 500，调试页中暴露 EVALEX=true、EVALEX_TRUSTED=false 及持久调试器 SECRET（H51dIIzgA8ugGHJjRuLX）。持有 SECRET 可访问 pinauth/console/eval 调试器接口，结合 PIN 枚举可进一步实现服务端任意代码执行（RCE），并泄露完整源码路径、栈帧与内部信息。","target":"http://127.0.0.1:5003/login","title":"Werkzeug 调试台暴露且 SECRET 泄露，可致任意代码执行 / Werkzeug Debugger Exposed with Leaked Secret (RCE Risk)","type":"rce"},"next_movements":[{"id":"report_debugger_risk","op":"done"}],"server_name":""}
```

