# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:32913/ 站点结构与输入点，来源：用户目标地址；验收：拿到首页 HTML、JS、表单/参数清单"},{"id":"xss","text":"定位可反射/存储的 XSS 注入点并构造 alert('XSS') 载荷验证执行，来源：recon 结果；验收：响应中被执行（回显或浏览器执行证据）"},{"id":"flag","text":"获取 flag（通常 XSS 触发后由 bot 或页面返回），来源：任务要求；验收：拿到 flag 明文"}],"current":"recon"}}
```

