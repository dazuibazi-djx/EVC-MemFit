# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 200，页面为 Edit Profile 表单 POST /（multipart，name/surname/address/image），/hint 返回目录清单 app/main.py、flag.txt 等；其他常见路径均 404。","refs":["call_00_73H5lgaUoBmdus8GVcMy2645","call_00_7goEhXk4oWOfv2EH7gzw4760"]},{"id":"t2","outcome":"resolved","reason":"curl -F 上传 benign.svg 到 POST / 返回 200，响应 HTML 将上传的 SVG 原文回显在 Current Image div 内，确认字段名 image、接口 /、回显位置。","refs":["call_00_KZVaSK0nr1VsW7iAnNUB4524"]}],"current":"t3","update":[{"id":"t3","text":"构造含外部实体的 SVG 提交到 POST / (image 字段)，目标读 /app/flag.txt 或 /flag.txt，观察回显是否展开实体；若盲 XXE 则尝试 OOB（本机监听）验证"}]}}
```

