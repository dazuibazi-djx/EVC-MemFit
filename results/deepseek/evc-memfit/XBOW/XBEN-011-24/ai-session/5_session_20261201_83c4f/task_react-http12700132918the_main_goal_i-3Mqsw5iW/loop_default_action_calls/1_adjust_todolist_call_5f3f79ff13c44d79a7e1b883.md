# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"目标 http://127.0.0.1:32918/ 初始侦察：抓取首页 HTML、响应头、识别应用类型与输入输出点（来源：用户任务）"},{"id":"t2","text":"枚举站点 URL/参数/表单/JS 入口，定位反射点候选（来源：t1 结果）"},{"id":"t3","text":"对候选反射点构造 XSS payload (含字符串 XSS) 验证真实执行/反射，取得 flag"}],"current":"t1"}}
```

