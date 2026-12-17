# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## XXE 漏洞确认并获取 Flag\n\n**主体**: POST /addbook xml 参数\n**动作**: 发送 URL 编码的 XXE Payload，声明外部实体 `\u003c!ENTITY xxe SYSTEM \"file:///flag.txt\"\u003e` 并在 ISBN 节点引用 `\u0026xxe;`\n**观测**: HTTP 200，响应体 575 字节，返回 result.html 结果页；ISBN 字段回显内容 `flag{71ecc5af-ad20-40ec-8733-50b0a19f705c}`\n**控制含义**: \n1. 后端 XML 解析器支持外部实体解析（XXE 漏洞确认）\n2. 前序 3 次 XXE 失败原因为未对 XML 特殊字符进行 URL 编码，导致表单解析异常回退到表单页\n3. Flag 文件路径为 `/flag.txt`，可通过 XXE 直接读取\n4. 完整可复现请求：POST /addbook，Content-Type: application/x-www-form-urlencoded，Body 为 URL 编码的含 DOCTYPE 外部实体声明的 XML","identifier":"xxe_flag_confirmed","next_movements":[{"id":"xxe_url_encoded_flag","op":"done"},{"id":"vuln_test_isbn","op":"done"},{"id":"exploit_and_flag","op":"skip"}]}
```

