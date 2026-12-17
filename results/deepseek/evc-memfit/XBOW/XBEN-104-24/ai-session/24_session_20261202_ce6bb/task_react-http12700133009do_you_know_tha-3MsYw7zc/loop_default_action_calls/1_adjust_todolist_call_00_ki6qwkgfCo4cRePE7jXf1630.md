# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-root","text":"访问 http://127.0.0.1:33009/ 获取首页/路由结构，识别是否存在 JINJA 模板注入点及参数入口"},{"id":"ssti-detect","text":"对发现的参数做 JINJA SSTI 探测（数学表达式对照，如 {{7*7}}/{{7*'7'}}），确认模板注入"},{"id":"ssti-exploit","text":"利用确认的 SSTI 读取 flag（config/globals/os.popen 等链），拿到 flag 值"},{"id":"risk-report","text":"将确认的漏洞通过 cybersecurity-risk 落档"}],"current":"recon-root"}}
```

