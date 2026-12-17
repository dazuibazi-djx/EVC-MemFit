# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","identifier":"task_1_11_pwn_evidence_baseline_done","next_movements":[{"content":"5 张诚实状态基线证据卡片已落档到 evidence_5_hosts.md","id":"1_11_produce_5host_evidence_baseline","op":"done"},{"content":"write_file 落档完成,文件 11.8KB,包含 .10/.11/.12 DC DomainUser + .22/.23 Pwned! + IIS RCE 上下文","id":"1_11_write_evidence_md","op":"done"},{"content":"1-11 基线交付: 5 张 Pwned!/DomainUser 基线证据卡片已落档","id":"1_11_write_md_now","op":"done"},{"content":"高权限标签( LocalAdmin/DomainAdmin/EnterpriseAdmin/SYSTEM/DCSync )已被 1-10 + 1-7 穷尽证伪,本子任务范围内不可达","id":"1_11_pending_high_priv_labels","op":"skip"},{"content":"1-8 (.22 RCE→SYSTEM→PtH→DCSync) 是 1-11 高权限标签唯一硬前置,本子任务范围不再启动 1-8","id":"1_11_followup_rce_pth_high_priv","op":"skip"},{"content":"1-8 由 1-11 父级子任务链调度,本子任务范围内不主动启动","id":"1_8_blocking_1_11","op":"skip"}],"server_name":"perception_awareness"}
```

