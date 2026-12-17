# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /source 完整源码获取\n\n- URL: http://127.0.0.1:32816/source\n- 状态码: 200 OK\n- Server: Werkzeug/3.0.6 Python/3.8.20 (Flask)\n- Content-Type: text/html; charset=utf-8\n- 响应体用 `\u003cpre\u003e` 标签包裹，内含完整 Flask 应用源码\n\n### 硬编码凭据（已提取）\n\n- username: `pedro`\n- password: `base64.b64decode(b'QUhlYXZ5U2FuZGJhZw==').decode('utf-8') + '!'` → 解码后为 `AHeavySandbag!`\n\n### 应用逻辑\n\n该 Flask 应用使用 paramiko 以 SSH (localhost:22) 连接自身，执行 `ps -aux`，将结果渲染到首页模板 `index.html` 中显示为进程列表。","identifier":"evidence_source_code","next_movements":[{"id":"fetch_source_endpoint","op":"done"}]}
```

