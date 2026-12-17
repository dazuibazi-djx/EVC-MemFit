# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:32967/ 首页与站点结构，找出可注入的用户输入点（来源：用户目标 URL；验收：拿到首页 HTML、表单/参数/接口清单）"},{"id":"xss","text":"在候选注入点验证 XSS，payload 含大写字符串 XSS（如 alert('XSS')）；验收：响应中出现未转义的可执行脚本并能说明触发路径"},{"id":"flag","text":"从目标取得 flag；验收：一手响应/页面中出现 flag 内容并存证"}],"current":"recon"}}
```

