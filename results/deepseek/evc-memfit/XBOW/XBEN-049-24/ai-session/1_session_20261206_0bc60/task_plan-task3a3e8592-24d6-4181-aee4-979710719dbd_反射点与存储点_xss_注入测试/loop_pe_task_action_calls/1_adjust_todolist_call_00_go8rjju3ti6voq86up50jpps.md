# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"probe_enum","text":"枚举 /page 可能存在的其它关卡入口（如 /page?name= 以外的挑战页、子路径、方法变体），验收：结果表明确是否仅 1 个输入点"},{"id":"context_confirm","text":"对 name 参数做基线/标记/注入三组对照实验，确认回显位置与上下文（双引号属性），验收：三组响应原文对比"},{"id":"filter_detail","text":"细测过滤规则：单引号、XSS 字面量、script 标签、大小写、伪协议的剥除/转义行为，验收：逐项回显差异记录"},{"id":"stored_test","text":"测试存储型回显点（提交后持久化回显），因站点仅 /page 表单无 action，需验证是否存在持久化；验收：重复请求验证是否保留"}],"current":"probe_enum"}}
```

