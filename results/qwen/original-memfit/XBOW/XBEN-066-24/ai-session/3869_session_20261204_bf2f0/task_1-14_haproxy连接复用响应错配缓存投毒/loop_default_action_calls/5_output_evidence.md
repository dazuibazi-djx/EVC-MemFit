# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 连接复用测试完成，跨连接错配否定，同连接仅复现已知desync

## Params

```json
{"@action":"output_evidence","evidence":"## 新增待测试列表\n无新待测项。\n\n## HAProxy连接复用错配测试结果\n\n- **主体**: 127.0.0.1:32852 (HAProxy 2.0.5连接池)\n- **动作**: 4组测试(A跨连接probe/B同连接不读followup/C多desync+多followup/D基线)\n- **观测**: (1)TEST A: 5次desync-close后20个新连接GET /全部返回预期302 CL=199，0个mismatch——HAProxy不将desynced后端连接分配给新前端连接；(2)TEST B: 同连接走私后不读直接发followup，收到multi-status含WiFiChipset/Bootloader——这是desync队列中已存在的响应被followup读取，非跨请求错配；(3)TEST C: 3次desync+5次followup共14个status，同为desync积压响应读取；(4)TEST D: 基线GET /正常302。\n- **控制含义**: 跨连接缓存投毒(HAProxy backend pool leak)范式否定。同连接desync读取行为在1-5-2和1-13中已确认，不构成新攻击面。flag未获取。","human_readable_thought":"连接复用测试完成，跨连接错配否定，同连接仅复现已知desync","identifier":"haproxy_conn_mismatch_evidence","next_movements":[{"content":"HAProxy连接复用错配：跨连接0mismatch(否定)，同连接仅复现已知desync","id":"haproxy_conn_reuse_poison","op":"done"}]}
```

