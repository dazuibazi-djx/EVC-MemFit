# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"测试路径规范化/大小写变体能否绕过 Apache 访问控制读取受保护内容（//flag、/./flag、/%2e/flag、/flag%0a、/FLAG、/flag/、/flag%00 等；对比基准 401，验收：出现 200 且响应体含非 401 页面）"},{"id":"t5","text":"待探索：Basic 凭据校验始终 500 是否可作为正确凭据的区分 oracle（需找到返回 200 或内容差异的凭据组合）"}],"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 401 + WWW-Authenticate: Basic realm=\"Protected Area\"，Server: Apache/2.4.25 (Debian)；无 HTML 登录表单，认证为 HTTP Basic（item 342）。","refs":["item:342"]},{"id":"t2","outcome":"dismissed","reason":"目标不含 HTML 登录表单/参数提交，仅 HTTP Basic Auth，SQL 注入/参数篡改/JWT 路径不适用（item 342）。","refs":["item:342"]},{"id":"t3","outcome":"resolved","reason":"对照实验：Authorization scheme 为 Basic 时（含空值、无 padding、任意凭据）均 500；Bearer/Digest/无该头均 401。分离出触发条件为 Basic 凭据校验阶段，非并发偶发（item 386 六变体并发1）。","refs":["item:351","item:367","item:374","item:386"]}],"current":"t4"}}
```

