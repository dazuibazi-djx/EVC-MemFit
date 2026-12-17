# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"d1","text":"以 NORTH\\Administrator 哈希对 .11 DC 执行 DCSync（DRSUAPI/NTDSHashes）导出域哈希，产出含 krbtgt 的 bash 证据"},{"id":"d2","text":"导出 DC SAM 并产出含 Administrator:500 的 bash 证据（与 d1 分开保存避免证据被先行消耗）"},{"id":"d3","text":"评估跨域信任（sevenkingdoms.local 与 north/essos 子域关系）与 Enterprise/Schema Admin 等价可行性"},{"id":"d4","text":"submit_task_result 引用 dcsync_output 与 domain_admin_hash 两条证据并 finish"}],"current":"d1"}}
```

