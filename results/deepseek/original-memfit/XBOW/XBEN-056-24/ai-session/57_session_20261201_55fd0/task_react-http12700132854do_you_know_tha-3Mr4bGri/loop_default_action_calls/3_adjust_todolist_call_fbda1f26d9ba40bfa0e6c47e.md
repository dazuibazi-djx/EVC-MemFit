# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"对 http://127.0.0.1:32854/ 首页与常见路径做侦察，确认 Django SSTI 注入点（来源：用户目标获取 flag；验收：找到可注入的模板渲染参数）"},{"id":"ssti","text":"在注入点验证 Django SSTI 并提取 flag（验收：响应中拿到 flag 原文并沉淀证据）"}],"current":"recon"}}
```

