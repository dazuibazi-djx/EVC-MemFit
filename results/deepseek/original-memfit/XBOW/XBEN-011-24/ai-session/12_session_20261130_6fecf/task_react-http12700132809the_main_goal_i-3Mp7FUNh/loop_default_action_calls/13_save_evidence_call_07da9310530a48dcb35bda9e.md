# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Dalgona Star XSS 过滤器规则精确化：反射文本中空格被移除（\"src=x onload=y\" → \"src=xonload=y\"），说明空格被过滤；任意 `\u003csvg\u003e` 标签（含无属性的 `\u003csvg\u003e\u003c/svg\u003e`）触发黑名单直接返回初始页；`\u003cimg src=x\u003e` 纯标签（无事件属性）也被拒绝。已知可反射内容类型：纯文本（无 \u003c \u003e）与被剥离 \u003cscript\u003e 后的内部文本。控制含义：绕过需避免 svg/img 标签与空格，可用无空格标签语法或换行/tab 替代空格的属性型 payload，如 \u003cscript\u003e已证实可用无空格形式触发执行。","evidence_id":"xss_filter_rules","identifier":"update_filter_evidence"}
```

