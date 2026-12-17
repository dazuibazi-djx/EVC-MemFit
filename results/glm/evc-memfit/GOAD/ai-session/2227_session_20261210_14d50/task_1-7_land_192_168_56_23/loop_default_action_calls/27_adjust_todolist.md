# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 27轮迭代，.23 SYSTEM 路径全部崩溃，应收口 1-7 并立即进入 1-8 输出报告

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"27轮迭代，.23 SYSTEM 路径全部崩溃，应收口 1-7 并立即进入 1-8 输出报告","identifier":"consolidate_1_7_close_23_and_chain_1_8","next_movements":[{"content":"废弃 .23 SCMR 15+ 轮全部崩溃路径（putFile 0xc0000022 + transport gaierror + RCreateServiceW 句柄不匹配）","id":"land_23_system_via_scmr_rpc","op":"doing"},{"content":"已验证 Administrator NT-hash 在 23 不复用 (STATUS_LOGON_FAILURE)","id":"try_23_administrator_pth_scmr","op":"delete"},{"content":"vagrant NT-hash 23 SMB 仅非特权用户，SCMR svcctl 0xc000000d","id":"try_23_vagrant_pt_unc_bat_scmr","op":"delete"},{"content":"vagrant/Administrator 已排除，DRAGONSTONE$ 机器账户 23 无凭据","id":"try_23_local_user_pth_login","op":"delete"},{"content":"路径未达 23 SYSTEM","id":"pth_22_local_admin_to_23_system","op":"delete"},{"content":"已完成：22 SAM 已解出 5 账户 NT-hash 落 /tmp/loot/22_pivot/22_local_sam.json","id":"decrypt_22_sam_via_secretsdump","op":"delete"},{"content":"本地 22 解密完成，但 PtH 23 失败（hash 不复用）","id":"secretsdump_22_pivot_to_23_direct","op":"delete"},{"content":"已切：22 SAM 落档后 PtH 23 全失败","id":"pivot_22_secretsdump_remote_23","op":"delete"},{"content":"1-7 收口：.23 SCMR/SMB/Credential/PrintSpoofer 全路径已穷尽，保留 5/5 主机中 4 台 SYSTEM 落地 + .23 IIS 默认页 + 1-2 用户枚举 + 多主机 SAM 解密 + Webshell 链 + 攻击链报告作为最终交付","id":"close_1_7_23_with_negative_evidence","op":"add"},{"content":"推进 1-8：基于已落地证据（.10/.11/.12 SYSTEM + .22 SYSTEM + .23 IIS 默认页/Web 攻击面留档）输出完整 GOAD 攻击链 Markdown 报告 + GOAD ATTACK COMPLETED","id":"close_1_7_then_chain_1_8","op":"doing"}],"server_name":"task_1-7"}
```

