# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"t3","text":"利用 SQLi 提取数据：已取库名 challenge、表 contact/flag、flag 表列 id/flag；但 flag.flag 长度为 0（空值）、count(*)=1，库内无其他行。继续排查 flag 真实位置（其他库、文件读取、MySQL 变量等）并输出 flag 字符串（验收：一手响应中出现 flag）"}]}}
```

