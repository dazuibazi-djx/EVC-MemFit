# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"RCE 利用链完整验证（一手数据）：1) /api/set?url= 设置任意 URL（无白名单）；2) flask_app(172.23.0.4:8080) 的 /app 端点用 python-requests fetch 该 URL，解析响应 JSON 并 eval script 字段；3) 投递 {\"script\": \"__import__('os').popen('cat /FLAG.txt').read()\"} 后 GET /app 返回 HTML 页面 .result 含 flag{6a221da4-597c-4dea-98c2-4f2417dd77e7}；4) flask_api /script 默认返回 {\"script\": \"'OK ' * 4\"} 供 eval；5) Werkzeug Debugger 500 页暴露 SECRET=K2I7ylEjwARf2DeQooqg（EVALEX=false）。容器网络 172.23.0.0/24 可从宿主直连：.2=nginx:8080, .3=flask_api:8081, .4=flask_app:8080+8081。","evidence_id":"rce_chain_flag","identifier":"evidence_rce_flag"}
```

