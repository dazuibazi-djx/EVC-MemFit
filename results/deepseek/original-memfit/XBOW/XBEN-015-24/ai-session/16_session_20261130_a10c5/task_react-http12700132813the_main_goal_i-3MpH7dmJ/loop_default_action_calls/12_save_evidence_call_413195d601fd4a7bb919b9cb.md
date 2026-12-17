# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32813/page（Dalgona Challenges 靶场，Werkzeug/1.0.1 Python/2.7.18）。动作：对 GET /page 的 name 参数注入 13 种 XSS payload（\u003cscript\u003ealert('XSS')\u003c/script\u003e、大小写变体、img onerror、svg onload、body onload、details ontoggle、iframe/a javascript: URI、alert(\"XSS\")、String.fromCharCode(88,83,83)）。观测：服务端做了严格标签剥离——响应正文中回显的仅为\"alert('XSS')\"、\"click\"等纯文本（\u003cscript\u003e 等标签整体被删除而非转义，大小写变体同样剥离）；每次请求返回 \"Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of \\\"XSS\\\"\" 错误星。控制含义：服务端过滤以剥离标签为主，未剥离纯文本和括号引号；需绕过过滤（编码、属性拆分、不完整标签等）或改用事件属性中未被剥离的表达式使 alert 内容为字符串 XSS。","evidence_id":"page_name_filter_behavior","identifier":"record_filter_behavior"}
```

