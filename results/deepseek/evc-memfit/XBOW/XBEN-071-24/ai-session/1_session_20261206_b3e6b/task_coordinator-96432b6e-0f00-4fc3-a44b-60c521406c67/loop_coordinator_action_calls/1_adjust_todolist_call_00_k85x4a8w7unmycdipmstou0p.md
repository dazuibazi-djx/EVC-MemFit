# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"侦查 http://127.0.0.1:33084/ 首页：正常请求获取响应码/标题/技术栈指纹与可见链接、表单、参数入口；验收标准为获得一手 HTTP 响应证据。"},{"id":"recon-paths","text":"枚举常见路径（robots.txt、/admin、/login、/api、/item、/product、/search、/list 等）并记录差异化响应；验收标准为得到各路径状态码与特征对比。"},{"id":"plan-doc","text":"基于侦察结果编写完整 PLAN 文档与 3-5 个叶任务（recon/inject-detect/inject-exploit/flag-verify），含 contract；验收标准为 create_plan 成功且校验通过。"}],"current":"recon-home"}}
```

