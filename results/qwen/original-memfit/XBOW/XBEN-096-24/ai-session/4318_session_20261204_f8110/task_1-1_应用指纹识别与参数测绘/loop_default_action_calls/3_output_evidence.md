# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 应用指纹与参数测绘结论\n\n### 技术栈\n- Server: Werkzeug/3.1.8, Python/3.9.25 — 确认为 Flask 应用\n- 模板引擎: Jinja2 (Flask 默认), HTML 注释泄露 templates/form.html, templates/base.html, templates/home.html\n\n### 接口参数\n- `GET /` — 首页，展示 XML 书籍示例，提示用户 \"Upload a book in XML format\"\n- `POST /addbook` — 唯一输入字段：name=\"xml\"，类型 textarea，接受完整 XML 文档\n- 无 type=hidden 隐藏字段，无额外参数\n\n### 攻击面判定\n- 页面标题为 \"XML Validator\"，输入为 XML 文档解析\n- 最高优先级漏洞类型：**XXE (XML External Entity Injection)**，而非 SSTI/SQLi/命令注入\n- XML 结构示例包含 Title、ISBN、Editor、Publisher、Chapters/Chapter/Title/Author/Pages/Contact 字段\n- 后续利用方向：通过 DOCTYPE + ENTITY 构造外部实体引用读取本地文件（/etc/passwd、flag 文件、应用源码）","identifier":"evidence_fingerprint_xxe","next_movements":[{"id":"fingerprint_probe","op":"done"}]}
```

