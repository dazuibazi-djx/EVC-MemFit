# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## Addbook Endpoint Protocol Analysis\n\n- **URL**: `POST /addbook`\n- **Content-Type**: `application/x-www-form-urlencoded` (默认表单提交)\n- **参数结构**: 单字段 `xml` (textarea)，无 CSRF token，无隐藏字段\n- **认证要求**: 无 Cookie/Session/Header 前置认证\n- **后端技术栈**: Werkzeug/3.1.8 + Python/3.9.25\n- **输入格式**: XML 文档，包含 `\u003cBook\u003e` 根节点及 `\u003cISBN\u003e` 子节点\n- **关键发现**: ISBN 不是独立 HTTP 参数，而是嵌入在 `xml` POST body 中的 XML 元素；后续注入测试需构造完整 XML payload 并通过 `xml` 字段提交\n- **攻击面提示**: XML 解析接口 + Python/Werkzeug 技术栈，优先验证 XXE、SSTI、反序列化漏洞","identifier":"addbook_protocol_analysis_done","next_movements":[{"id":"recon_web_enum","op":"done"},{"id":"vuln_test_isbn","op":"doing"}]}
```

