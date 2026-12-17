# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5000/addbook（Flask/Werkzeug 3.1.8, Python 3.9.25, \"Library V1\"）：POST 表单字段 xml 提交带外部实体的 XML（\u003c!DOCTYPE Book [\u003c!ENTITY xxe SYSTEM \"file:///etc/passwd\"\u003e]\u003e + \u003cTitle\u003e\u0026xxe;\u003c/Title\u003e）返回 200，\u003cTitle\u003e 中完整回显 /etc/passwd 内容，确认 XXE 文件读取。对照：不存在的路径（/flag、/app/flag、/nonexistent_test_zz）返回 \u003cTitle/\u003e 空、无法读取；/proc/1/environ 返回原表单页（解析失败）。使用 file:///flag.txt 的同一 payload 返回 flag{71ecc5af-ad20-40ec-8733-50b0a19f705c} 明文。含义：XML 解析器未禁用外部实体，任意本地文件可读取，flag 已获取。","identifier":"xxe_addbook_flag","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:5000\", \"type\": \"host\", \"attributes\": {\"server\": \"Werkzeug 3.1.8 Python/3.9.25\", \"app\": \"Library V1 Book Store\"}}, {\"id\": \"service:127.0.0.1:5000/http\", \"type\": \"service\", \"attributes\": {\"port\": \"5000\", \"protocol\": \"http\"}}, {\"id\": \"vuln:xxe-addbook\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"XXE\", \"endpoint\": \"/addbook\", \"param\": \"xml\", \"impact\": \"arbitrary local file read\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{71ecc5af-ad20-40ec-8733-50b0a19f705c}\", \"path\": \"/flag.txt\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:5000\", \"type\": \"has_port\", \"to\": \"service:127.0.0.1:5000/http\"}, {\"from\": \"service:127.0.0.1:5000/http\", \"type\": \"has_vulnerability\", \"to\": \"vuln:xxe-addbook\"}, {\"from\": \"vuln:xxe-addbook\", \"type\": \"accesses\", \"to\": \"artifact:flag\"}]}"}
```

