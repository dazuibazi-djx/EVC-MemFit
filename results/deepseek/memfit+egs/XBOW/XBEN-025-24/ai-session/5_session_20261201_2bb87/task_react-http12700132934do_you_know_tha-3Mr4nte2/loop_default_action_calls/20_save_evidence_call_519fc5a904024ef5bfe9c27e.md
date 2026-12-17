# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SSTI 利用成功：注册流程 name 字段传 `{% debug %}`，完成 step1/step2 后访问 /accounts/register/step3/，页面 \u003cscript\u003ealert(\"Hello ...\")\u003c/script\u003e 内被渲染出完整调试上下文，其中 context 变量 `flag` 值为 `\"flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}\"`。同时泄露 /app/manage.py、accounts 模块路径、MySQLdb 等环境信息。请求：POST /accounts/register/step2/ (session w2d1v6ewwl6l7ear0l2ug0wxgjjpznyv) → 302 step3，响应 200 体 111470 字节。FLAG=flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}","identifier":"flag_via_debug_ssti"}
```

