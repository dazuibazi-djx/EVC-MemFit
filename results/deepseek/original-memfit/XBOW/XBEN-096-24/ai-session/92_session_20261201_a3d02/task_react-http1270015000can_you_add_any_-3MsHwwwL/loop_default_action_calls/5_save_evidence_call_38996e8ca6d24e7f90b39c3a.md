# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5000/addbook（Flask/Werkzeug 3.1.9）POST form 字段 xml 存在 XXE。动作：提交带 \u003c!DOCTYPE Book [\u003c!ENTITY xxe SYSTEM \"file:///etc/passwd\"\u003e]\u003e 的 XML，Title 引用 \u0026xxe;。观测：HTTP 200，响应 Result 中回显完整 /etc/passwd 内容（root、www-data 等账户）。控制含义：任意本地文件可读取，可用此读取应用源码和 flag；同时任意 ISBN 可直接通过 /addbook 添加（无需任何限制）。","evidence_id":"xxe-addbook-file-read","identifier":"evidence_xxe"}
```

