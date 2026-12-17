# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"filter_detail","outcome":"resolved","reason":"14 组单变量实测已完成：单引号不被剥除（'\"xssmark 原样）、小写/大写/混合大小写 XSS 均保留；\u003cscript 标签被大小写不敏感剥除（SCRIPT/ScRiPt/script 均删）；裸 \u003cscript\u003emark\u003c/script\u003e 整块剥除无回显；javascript: 触发 500，vbscript:/data: 原样保留；img onerror、svg onload、反引号均原样存活。逐项回显差异已记录于 saved_d81cb689b72d507b","refs":["saved_d81cb689b72d507b"]}],"current":"stored_test"}}
```

