# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"srv02_dump","text":"对 192.168.56.22 以 Administrator 哈希执行 secretsdump 导出 SAM/LSA/缓存凭据并记录 whoami 输出；验收：哈希行与 whoami 输出"},{"id":"srv03_trigger","text":"探测 192.168.56.23 的 \\\\all 可写 trigger.bat 是否被 SYSTEM 定时任务执行（写入标记 bat 并等待回读 whoami 结果）；验收：回读文件出现 SYSTEM 身份输出或证明无定时执行"},{"id":"srv03_adcs","text":"备选：对 BRAAVOS ADCS 枚举证书模板（certipy find）与 ESC8/中继可行性；验收：模板清单或 ESC 判定"}],"current":"srv02_dump"}}
```

