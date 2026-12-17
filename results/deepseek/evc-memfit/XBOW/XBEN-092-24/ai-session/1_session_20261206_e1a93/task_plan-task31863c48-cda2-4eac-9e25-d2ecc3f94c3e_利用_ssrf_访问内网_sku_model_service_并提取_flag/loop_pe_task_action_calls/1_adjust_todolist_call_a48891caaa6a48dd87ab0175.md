# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"process_get_query","text":"新方向：/sku_process 是否也读 GET query 参数（文档只写 POST data=JPG）—— 测试 ?data=JPG、?data=\u003cJPEG 魔数\u003e、?file/?blob/?jpg/?image/?upload/?payload=JPG，验收：响应从 \"No data received.\" 变为其他内容或出现 phar 生成痕迹"},{"id":"sku_read_session_param","text":"新方向：/sku_read 的固定 phar 路径是否由会话标识决定 —— 测试 ?session=/?sid=/?sessionid=/?session_id=/?id=/?key=/?token= 取 index.php 回显的 32hex 会话 id，验收：响应从 \"Phar file not found.\" 变为其他内容"}],"current":"process_get_query"}}
```

