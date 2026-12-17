# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"目标 http://127.0.0.1:5003/ 定向侦查：抓取首页、识别框架/端点/表单与默认凭据来源"},{"id":"auth","text":"使用默认凭据登录，验证会话机制并枚举登录后功能（事务、提醒等）"},{"id":"vuln","text":"对登录后功能做漏洞测试（越权/IDOR、注入、模板注入、文件包含等），获取 flag"},{"id":"report","text":"确认的风险经 save_evidence + cybersecurity-risk 落档，输出渗透结论"}],"current":"recon"}}
```

