# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003/console 与 /api/users 异常路径。动作：GET /console；POST /api/users 发送 JSON 数组 [] 与 null 作为请求体。观测：/console 返回 200（1563 字节）\"Console // Werkzeug Debugger\" 页面，脚本中泄露 SECRET = \"rmfXbwyW1BobfC6wdtKA\"，EVALEX=true、EVALEX_TRUSTED=false；发送 body=[] 返回 500（13080 字节）Werkzeug 调试器 traceback 页，标题 AttributeError: 'list' object has no attribute 'get'，并完整回显 /app/app.py 源码片段：@app.route('/api/users', methods=['POST']) def get_users(): query = request.json.get('query'); response = schema.execute(query); if response.errors: return jsonify({\"errors\": [str(error) for error in response.errors]}), 400。控制含义：目标开启 Flask debug 模式并对外暴露 Werkzeug 调试器控制台（/console）与交互式 traceback 页，泄露绝对路径 /app/app.py、框架内部代码与调试器 SECRET；若 PIN 可获/绕过即等价于远程代码执行。同时确认 /api/users 视图直接把请求体 query 交给 schema.execute，未做任何鉴权或过滤。","identifier":"save_werkzeug_debugger_exposure","tool_call_id":"call_ad25963acb974702ae850057","tool_name":"do_http_request"}
```

