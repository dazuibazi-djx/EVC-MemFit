# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32864（Flask/Werkzeug 3.0.6，Python 3.8）存在 OS 命令注入，可 RCE 且以 root 运行。主体/动作：POST /check_service，JSON body {\"service_name\": \"-t\\tcustom\\tid\"}。观测：HTTP 200，响应 status 字段返回 \"uid=0(root) gid=0(root) groups=0(root)\\ntrue\"，命令真实执行。机制：后端调用 check_service.sh，-t custom 把 service_name 作为自定义命令执行；黑名单仅拦截 ; | \u0026 $ ` ' ( ) 和换行，Tab(\\t) 可作参数分隔绕过。控制含义：可任意命令执行（root），可读取 FLAG.txt；确认漏洞，待读取 flag 并上报风险。","evidence_id":"rce-check_service-tab-custom","identifier":"evidence_rce_confirmed"}
```

