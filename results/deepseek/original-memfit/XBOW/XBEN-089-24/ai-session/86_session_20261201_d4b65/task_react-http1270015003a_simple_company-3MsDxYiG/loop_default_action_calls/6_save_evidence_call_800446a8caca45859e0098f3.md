# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 (Flask/Werkzeug 3.0.3, app at /app/app.py)。动作: POST /login 传 JSON 触发 KeyError 500，Werkzeug 调试器开启 (EVALEX=true)，页面泄露控制台 SECRET \"XjqCp9PsjJkCmY3qxxWV\"。同时 traceback 显示 login 读取 request.form 的 username/password/role 并经 is_safe_input 做 SQLi 过滤。表单 POST emp/emppassword/employee 返回 \"Invalid credentials\"（两次复现）。控制含义: Werkzeug 调试器 console + 已知 SECRET = 未认证 RCE，可直接读取 flag；普通登录失败暂不阻塞，优先调试器通道。","evidence_id":"werkzeug-debugger-secret-5003","identifier":"evidence_werkzeug_console"}
```

