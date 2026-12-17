# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"acceptance":"监听端收到包含 flag 内容的数据","id":"cmdi-1","text":"命令注入已确认（url 参数，引号闭合型），搭建本地回连监听并外带读取 flag 与 flag 路径"},{"acceptance":"cybersecurity-risk 返回风险记录","id":"risk-cmdi","text":"将已确认的 /add_url url 参数命令注入上报为安全风险并附带原始请求报文"}],"close":[{"id":"recon-1","outcome":"resolved","reason":"已获得首页与 /add_url 表单：Werkzeug/Python3.8，入口 POST /add_url 参数 url（form 编码，返回 JSON message/success），删除接口 POST /delete_url/\u003cid\u003e，首页回显已存 URL 列表"}],"current":"cmdi-1"}}
```

