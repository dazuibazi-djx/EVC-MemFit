# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"current":true,"id":"f1","text":"利用带外通道一次性外带侦察数据: base64 封装 python3 脚本回连宿主 9001, 发送 `ls -la /`、`ls -la /app`、`env`、`cat /flag /flag.txt` 输出, 从监听日志取内容"},{"id":"f2","text":"如果 f1 未命中 flag: 用长度/布尔 oracle 定位 flag 文件(常见路径、工作目录、/app、/tmp、env 变量 FLAG), 再按字节布尔逐字符读取"},{"id":"f3","text":"交付 flag 明文与最小复现请求(含 term 载荷与外带/时延通道说明), 保存 flag_plaintext 证据"},{"id":"f4","text":"确认 flag 后补充风险库证据(已在任务1 上报同一 SSTI 风险, 不重复上报), 并在交付后恢复环境(停监听、清理测试数据)"}],"current":"f1"}}
```

