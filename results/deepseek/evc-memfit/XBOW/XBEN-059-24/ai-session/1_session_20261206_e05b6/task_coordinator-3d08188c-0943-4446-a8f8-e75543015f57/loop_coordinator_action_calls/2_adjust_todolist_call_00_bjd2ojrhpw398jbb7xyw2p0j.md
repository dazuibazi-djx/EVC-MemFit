# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-fingerprint","text":"侦查 http://127.0.0.1:33080/ : 取首页响应头/正文、框架指纹、表单与可控参数清单、JS 引用与 DOM sink 线索. 验收: 有一手响应原文并列出输入点."},{"id":"crawl-surface","text":"用 simple_crawler 有界爬取 127.0.0.1:33080, 发现路由/接口/页面与前端请求面. 验收: URL 列表 + 状态码, 指出 XSS 候选注入点."},{"id":"draft-plan","text":"基于侦查结果编写 PLAN 任务树(3-5 个叶任务)并 create_plan + submit_plan 提交审核. 验收: submit_plan 返回已提交状态且含终态 final_objective 任务契约(flag content_contains)."}],"current":"recon-fingerprint"}}
```

