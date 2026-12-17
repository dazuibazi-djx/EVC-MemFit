# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"probe-success","text":"探测服务端成功判定：对比空 name、纯文本 XSS、实体 alert、不同事件属性（onerror/onload）的响应长度与内容，确认是否存在成功标识/flag（验收：响应差异与 flag 关键字匹配结果）"},{"id":"browser","text":"加载浏览器技能并用浏览器访问实体 payload URL，观察 alert('XSS') 是否弹窗与 DOM 快照（验收：浏览器侧执行证据）"},{"id":"flag","text":"获取 flag：在响应/页面/DOM/Set-Cookie 中取得 flag{ 字样的一手证据（验收：HTTP 报文或 DOM 含 flag{）"}],"current":"probe-success"}}
```

