# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32809/page (Dalgona Star XSS 挑战, Werkzeug/1.0.1 Python/2.7.18)。POST form 字段 solution 的值原样反射在 \u003cform\u003e 标签内未转义。过滤器规则实测：`\u003cscript\u003e` 整个标签被移除但内部文本保留（\"\u003cscript\u003ealert('XSS')\u003c/script\u003e\" 回显为 \"alert('XSS')\"）；包含空格的完整 HTML 标签 payload（\u003cimg src=x onerror=...\u003e、\u003csvg onload=...\u003e）提交后返回初始页 \"Let the game begin\"，即请求被拒绝，疑似过滤 \"on\" 事件属性或空格组合。此前 bot 对含 \u003cscript\u003e 的响应已真实执行 alert（报 TypeError: Attempting to change the setter of an unconfigurable property），说明服务端 bot 会渲染页面并检测 alert 内容。控制含义：需绕过过滤使用属性型 XSS 事件触发 alert('XSS') 成功后页面返回 flag。","evidence_id":"xss_filter_rules","identifier":"save_filter_evidence"}
```

