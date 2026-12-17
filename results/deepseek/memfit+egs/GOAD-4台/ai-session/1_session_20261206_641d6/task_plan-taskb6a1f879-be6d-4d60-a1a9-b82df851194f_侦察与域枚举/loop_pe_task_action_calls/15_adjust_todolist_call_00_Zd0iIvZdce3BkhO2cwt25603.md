# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"r5","outcome":"resolved","reason":"共享枚举完成：三台 DC 允许空会话认证但 listShares 返回 STATUS_ACCESS_DENIED；SRV02(.22)/SRV03(.23) 以 guest 空密码登录成功并列出全部共享（ADMIN$/C$/IPC$/all/public，SRV03 额外 CertEnroll）；public 与 CertEnroll 对 guest 列举被拒（ACCESS_DENIED），仅 all 可读写。","refs":["item_id:613","item_id:641"]},{"id":"r7","outcome":"resolved","reason":"已递归列举并读取 SRV02 all 共享 17 个文件、SRV03 all 共享 5 个文件：均为历史攻击残留（sys22.txt/sys23who.txt=nt authority\\system、lsass.dmp 88MB、PrintSpoofer64.exe、cmd.aspx、mimidump.ps1、trigger*.bat），arya.txt 为剧情文本无凭证；未发现明文凭证或配置文件。","refs":["item_id:641","item_id:656"]}],"current":"r8"}}
```

