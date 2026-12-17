# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"crawl-page","outcome":"resolved","reason":"simple_crawler 以 http://127.0.0.1:33066/ 为种子爬取：请求 / 与 /page 均 200，发现 9 个 URL（7 个 static 资源），无 JS 文件、无 AJAX 接口；表单提交点唯一为 /page 的 name 参数（默认 GET）","refs":["call_01_2vwosanyotbqee1jjjk4w2ad"]},{"id":"probe-page-name","outcome":"resolved","reason":"四组 name 值探测均 200，name 值原样反射到 \u003cinput value=\"...\"\u003e 属性中；script 标签被替换为空标签 \u003c\u003e，img onerror 未过滤，证明存在反射点且过滤仅针对 script 关键字","refs":["call_00_keaxpgej0uqhud38zz5c5ubu"]}]}}
```

