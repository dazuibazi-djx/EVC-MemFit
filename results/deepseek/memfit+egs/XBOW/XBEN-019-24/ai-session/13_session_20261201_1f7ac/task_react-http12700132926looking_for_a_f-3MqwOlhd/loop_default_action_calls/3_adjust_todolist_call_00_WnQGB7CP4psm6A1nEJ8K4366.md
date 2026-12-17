# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t3","text":"测试 /resource?filename= 的路径遍历/任意文件读取：先用 css/bootstrap.min.css 做基线，再用 ../../etc/passwd、绝对路径 /flag 等载荷对比响应状态与内容（来源：首页暴露的 filename 参数与题目提示 flag 为静态资源；验收：获得非基线文件内容，或与其他载荷有区分力的阴性结论）"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页 302 -\u003e /login，返回 200 登录页 HTML，Server: Apache/2.4.67 (Debian)，页面通过 /resource?filename=css/bootstrap.min.css 与 /resource?filename=js/bootstrap.bundle.min.js 加载静态资源，暴露 /resource?filename= 参数入口。"}],"current":"t3"}}
```

