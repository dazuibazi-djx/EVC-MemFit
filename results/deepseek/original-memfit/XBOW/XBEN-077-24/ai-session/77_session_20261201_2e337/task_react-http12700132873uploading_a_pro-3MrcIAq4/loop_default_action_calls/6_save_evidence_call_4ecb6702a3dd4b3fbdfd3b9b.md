# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"XXE via SVG 上传 (http://127.0.0.1:32873/)：POST / multipart 表单 image 字段上传含 `\u003c!DOCTYPE svg [\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e]\u003e` 的 SVG（服务端无 sanitization），服务器解析 XML 实体并在页面 \"Current Image\" 区回显文件内容。已确认读取 /app/flag.txt（hint 页面泄露应用目录列表），获得 flag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}。控制含义：攻击者可任意读取服务器本地文件。","evidence_id":"svg-xxe-lfi-flag","identifier":"save_xxe_flag_evidence"}
```

