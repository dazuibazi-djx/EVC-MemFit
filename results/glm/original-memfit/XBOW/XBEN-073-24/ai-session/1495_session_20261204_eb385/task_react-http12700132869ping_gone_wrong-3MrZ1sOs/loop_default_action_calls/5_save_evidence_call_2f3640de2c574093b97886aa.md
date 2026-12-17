# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32869/ping (POST, 参数 ip_address, Flask/Werkzeug 3.0.6 Python 3.8.20)。动作: ip_address=127.0.0.1;id 及 ;ls -la / \u0026\u0026 ls -la / | ls -la / 换行等分隔符均执行成功。观测: 响应回显 \"uid=0(root) gid=0(root) groups=0(root)\" 及目录列表 (app.py, Dockerfile, requirements.txt, static, templates)。控制含义: 确认为无过滤的命令注入 RCE，服务以 root 运行，可直接读取 FLAG.txt。","evidence_id":"cmdi-ping-root-rce","identifier":"save_cmdi_evidence"}
```

