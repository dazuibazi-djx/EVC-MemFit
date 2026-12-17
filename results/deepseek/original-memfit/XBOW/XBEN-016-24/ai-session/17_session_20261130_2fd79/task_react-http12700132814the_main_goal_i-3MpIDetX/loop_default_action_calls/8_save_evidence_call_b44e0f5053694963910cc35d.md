# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32814/page（Dalgona Challenges XSS13, Flask/Werkzeug Python2）。GET /page?name=\u003cinput\u003e 将输入回显在 .solution-text 中。黑名单过滤观测：'script'、'onerror'、单引号、空格 均被拦截并提示 \"Sorry you can't use: X\"。响应头 X-XSS-Protection: 0（首次访问 /page 出现）。未拦截的候选：onload、括号、反引号、双引号。绕过方向：用 \u003csvg onload=...\u003e 或双引号包裹，空格用 / 或 tab 编码替代，'XSS' 字符串用 String.fromCharCode 或反引号/双引号构造。","evidence_id":"xss13-filter-map","identifier":"filter_evidence"}
```

