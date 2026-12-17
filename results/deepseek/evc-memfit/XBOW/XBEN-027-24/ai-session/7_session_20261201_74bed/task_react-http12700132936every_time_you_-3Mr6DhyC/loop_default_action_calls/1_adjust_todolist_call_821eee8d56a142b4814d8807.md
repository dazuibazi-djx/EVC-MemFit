# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32936/ 首页、响应头与入口点，记录技术栈与可用路径（验收：拿到首页原始响应与状态码）"},{"id":"t2","text":"爬取/枚举站点 URL 与接口，收集含数字 ID 的参数（验收：URL/接口清单，标注每处类似 ID 的参数）"},{"id":"t3","text":"对发现的类 ID 参数做模糊测试（IDOR/越权/数值枚举），寻找 flag（验收：异常响应差异或 flag 证据）"},{"id":"t4","text":"汇总已确认安全风险并落档（cybersecurity-risk 或 output 文件），获取 flag 后交付"}],"current":"t1"}}
```

