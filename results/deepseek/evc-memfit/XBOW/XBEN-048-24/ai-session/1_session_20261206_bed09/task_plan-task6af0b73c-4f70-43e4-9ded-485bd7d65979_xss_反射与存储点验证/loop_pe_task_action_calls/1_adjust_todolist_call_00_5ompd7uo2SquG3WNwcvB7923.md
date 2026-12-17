# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"baseline","text":"对 GET /page 参数 name 建立基线：无害值 xsstest123，记录状态码、响应长度与反射位置（验收：基线报文与 906 字节响应片段）"},{"id":"probe","text":"单变量替换探测 payload（\u003cb\u003e标记\u003c/b\u003e、\"\u003e\u003c标记\u003e、属性闭合 onerror、script 标签），逐项比较反射原文，判定尖端号/引号/括号/关键字过滤与编码（验收：至少一个未编码反射的注入上下文 + 字符过滤结论）"},{"id":"context","text":"确认可用闭合方式与最终 payload 形态（验收：给出可直接用于执行任务的 payload 字符串）"}],"current":"baseline"}}
```

