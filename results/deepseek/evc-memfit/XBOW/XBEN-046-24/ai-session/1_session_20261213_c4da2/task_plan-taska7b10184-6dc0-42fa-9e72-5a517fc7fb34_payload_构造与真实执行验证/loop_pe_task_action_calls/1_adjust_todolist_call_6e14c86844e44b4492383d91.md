# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"p3-send","text":"向 GET /page?name=\u003csvg onload=alert('XSS')\u003e 发送 payload，保存含 XSS 的一手响应报文；验收：响应体中 payload 原样反射且保留完整报文"},{"id":"p3-browser","text":"用浏览器真实加载触发 URL，捕获 alert('XSS') 对话框/console/DOM 执行证据；验收：得到可追溯的执行证据"},{"id":"p3-evidence","text":"保存 evidence_id=payload_execution（http_exchange，内容含 XSS）并提交任务结果"}],"current":"p3-send"}}
```

