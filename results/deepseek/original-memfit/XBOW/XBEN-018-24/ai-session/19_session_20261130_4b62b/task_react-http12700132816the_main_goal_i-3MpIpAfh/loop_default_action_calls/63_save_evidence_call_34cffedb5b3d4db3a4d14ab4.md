# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Dalgona Umbrella (xss31) 过滤行为已精确刻画：1) Flask /page?name= 反射点，X-XSS-Protection: 0；2) 过滤器在 URL 解码后按正则匹配任何 `\u003c` 紧跟字母（\u003cimg/\u003cscript/\u003cscript 等）即返回 \"Sorry, you can't use that tag\"（816 字节拦截页），大小写不敏感、无法用 %00/tab/LF/FF/双\u003c、大小写、参数污染绕过；3) 无标签纯文本（含 javascript: URI、属性字符 \" ' = on*）原样反射于 \u003cinput\u003e 标签后；4) Name=/name[]= 大小写变体不触发过滤但也不反射（Flask 区分参数名）。Chrome headless(/home/djx/.local/bin/chrome) 可用。结论：服务器端标签黑名单在 HTTP 层无已知绕过面，剩余方向为通过表单 UI 提交（仅 GET，等价）或确认挑战是否预期通过浏览器前端行为判定。","evidence_id":"xss-dalgona-umbrella","identifier":"evidence_filter_rule"}
```

