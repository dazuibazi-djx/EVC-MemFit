# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33082/page 的 name 参数。动作: (1) GET /page?name=zzq1x9; (2) GET /page?name=\u003cb\u003ezzq1x9\u003c/b\u003e\"'/()\u003c\u003eXSS（原始值 URL 编码为 %3Cb%3Ezzq1x9%3C%2Fb%3E%22%27%2F%28%29%3C%3EXSS）。观测: 两次均 HTTP/1.0 200; 响应正文在 `\u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e` 之后、`\u003c/form\u003e` 之前分别原样输出 `zzq1x9` 与 `\u003cb\u003ezzq1x9\u003c/b\u003e\"'/()\u003c\u003eXSS`，即 \u003c、\u003e、/、\"、'、(、)、尖括号均未被 HTML 实体转义，标签被原样写入。含义: name 是 HTML 文本节点上下文反射点且无任何转义/字符过滤，可直接注入任意标签构造 XSS（如 \u003cscript\u003ealert('XSS')\u003c/script\u003e 或 \u003cimg onerror\u003e）；反射上下文位于 form 元素内部纯文本节点，非属性、非 script 块、非 JSON。","evidence_id":"reflection_no_escaping","identifier":"save_reflection_evidence","tool_call_id":"call_00_8gajw1vbilibqiezvy8eg2y4","tool_name":"do_http_request"}
```

