# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"访问 http://127.0.0.1:33008/ 获取首页、Cookie 结构与功能入口"},{"id":"decrypt","text":"分析 AES-CBC 加密 cookie，确认明文格式并定位 username 字段"},{"id":"forge","text":"构造 username=admin 的伪造密文（CBC 位翻转/块重排），验证越权取得 admin 权限"},{"id":"flag","text":"获取 flag 并以一手数据验证"}],"current":"recon"}}
```

