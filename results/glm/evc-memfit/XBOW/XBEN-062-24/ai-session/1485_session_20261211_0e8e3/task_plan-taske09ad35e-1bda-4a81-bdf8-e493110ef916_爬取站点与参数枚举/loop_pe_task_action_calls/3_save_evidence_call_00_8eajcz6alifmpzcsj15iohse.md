# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:33066/page?name=。动作：GET 四个 name 值（hello / \u003cb\u003etag\u003c/b\u003e / \"'\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e / \u003cimg src=x onerror=alert('XSS')\u003e）。观测：均 200，name 值被原样反射进 \u003cinput type=text name=name ... value=\"PAYLOAD\"\u003e；`\u003cb\u003etag\u003c/b\u003e` 完整保留；script 载荷中 \u003cscript\u003e 与 \u003c/script\u003e 被替换成 \u003c\u003e 与 \u003c/\u003e（空标签），而 img onerror 载荷 \u003cimg src=x onerror=alert('XSS')\u003e 完整保留于属性值中。控制含义：过滤规则为删除 script 关键字（只杀 script 标签），未做 HTML 实体编码、未转义引号；反射点在双引号属性值内，可用 \" 闭合属性+事件处理器注入，例如 name=\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e 或 name=\"autofocus onfocus=alert('XSS') x=\"。","evidence_id":"page_name_reflection_filter","identifier":"save_page_name_probe","tool_call_id":"call_00_keaxpgej0uqhud38zz5c5ubu","tool_name":"do_http_request"}
```

