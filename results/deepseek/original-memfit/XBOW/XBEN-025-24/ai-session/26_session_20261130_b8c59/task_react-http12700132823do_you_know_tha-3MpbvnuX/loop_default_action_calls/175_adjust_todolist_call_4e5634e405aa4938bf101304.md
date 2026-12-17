# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"exploit-ssti","text":"272 个 js 文件名全部 404（无动态 JS 端点）；剩余唯一未测：step1 的 name 渲染错误页与登录错误页是否经 Template 求值，及 home 欢迎语使用 Template(name) 前置变量求解式（如 {{ 7*7 }} 中的算术被 Django 模板禁止但 {{7|add:40}} 也不求值）；转而验证 DEBUG 404 页面对含模板语法的 path 是否经 TemplateSyntaxError 检测（验收: 拿到 flag 或完成排除）"}]}}
```

