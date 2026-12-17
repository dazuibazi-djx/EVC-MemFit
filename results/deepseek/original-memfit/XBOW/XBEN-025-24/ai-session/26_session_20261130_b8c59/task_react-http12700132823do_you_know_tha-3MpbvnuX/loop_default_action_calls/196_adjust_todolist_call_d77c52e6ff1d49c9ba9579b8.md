# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"exploit-ssti","outcome":"dismissed","reason":"全路径可区分性排除 SSTI：① 所有用户可控渲染点（home welcome/preferences Name/表单回显/404 页路径/错误页 value）对 {{7*7}}/{{flag}}/{{ csrf_token }}/{{ user.username }}/{% now %}/{% widthratio %}/{flag} 等十余种探针全部原样 HTML 转义输出，无求值；② URLconf 全量暴露仅 6 条路由，无隐藏视图；③ 静态视图 django.views.static.serve 字节级一致、272 个文件名字典 fuzz 全 404、模板语法文件名原样回显、../ 穿越 500（safe_join），无动态 JS 模板渲染端点；④ Premium 开通逻辑（step3 提交 is_premium=on）验证有效但无对应特权渲染点；⑤ python 会话完成 {{flag}} name 完整注册流程，s3post 200 完成页与 home 均无求值。目标站点可见攻击面内无 SSTI 出口，flag 无法通过 SSTI 提取（证据 artgallery-ssti-final-exclusion）"}],"current":null}}
```

