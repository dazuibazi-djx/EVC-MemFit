# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:33050/ 首页与响应结构：请求首页获取标题、框架、表单/参数、JS 引用，判定应用类型与可注入点（验收：拿到首页一手响应与入口清单）"},{"id":"xss","text":"定位并验证 XSS 注入点，构造 alert('XSS') payload 触发（验收：响应/页面中 payload 原样反射且可执行，或存储型被持久化）"},{"id":"flag","text":"获取 flag（验收：一手数据中出现 flag 字符串）"}],"current":"recon"}}
```

