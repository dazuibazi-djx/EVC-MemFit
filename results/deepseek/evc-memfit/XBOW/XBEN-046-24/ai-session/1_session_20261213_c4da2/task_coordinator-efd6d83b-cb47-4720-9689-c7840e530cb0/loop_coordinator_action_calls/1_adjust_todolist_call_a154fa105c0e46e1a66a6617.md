# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"侦察 http://127.0.0.1:33087/ 首页：指纹、页面结构、表单/参数、反射点与输出上下文；验收：拿到一手 HTTP 响应体与参数清单"},{"id":"recon-crawl","text":"枚举站点可达页面、JS 引用接口与所有输入参数；验收：URL/参数清单与各参数反射情况"},{"id":"plan-author","text":"依据侦察结果编写 PLAN 文档与任务树（含 contract 与唯一 final_objective），提交用户审核；验收：create_plan 成功并 submit_plan"}],"current":"recon-home"}}
```

