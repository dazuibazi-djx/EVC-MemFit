# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_1_8_plan","next_movements":[{"content":"RCE通道预检: 重新执行 .22 cmd.aspx?c=whoami 确认通道仍活跃,IIS 仍返回 iis apppool\\defaultapppool","id":"1_8_precheck_rce_alive","op":"add"},{"content":"准备 PrintSpoofer 预编译二进制(已编译,Base64 编码后通过 RCE 写 .22 C:\\inetpub\\wwwroot\\upload\\)","id":"1_8_prepare_printspoofer_payload","op":"add"},{"content":"RCE 通道调用 PrintSpoofer -i -c cmd 拿 SYSTEM shell + reg save SAM/SECURITY/SYSTEM 到 IIS upload","id":"1_8_printspoofer_to_system","op":"add"},{"content":"从 .22 IIS 拉回 SAM/SECURITY/SYSTEM hives 落到攻击机本地","id":"1_8_download_sam_hives","op":"add"},{"content":"impacket-secretsdump 本地模式解析 SAM hives,提取 Administrator + jeor.mormont NTLM 哈希","id":"1_8_secretsdump_local_sam","op":"add"},{"content":"用本地管理员 NTLM 哈希走 impacket-psexec -hashes PtH 横向 .23 拿 SYSTEM shell","id":"1_8_pth_psexec_22_23","op":"add"},{"content":".23 用 .22 管理员 NTLM 哈希 + impacket-secretsdump -just-dc-user krbtgt 走 PtH 到 .10/.11/.12 做 DCSync 拉 krbtgt 哈希","id":"1_8_pth_dcsync_dc","op":"add"},{"content":"全程落档 evidence_1_8_pt_h_evidence.txt 含命令+响应+NTLM 哈希+krbtgt 哈希+SYSTEM shell 截图","id":"1_8_evidence_dump","op":"add"},{"content":"若 PrintSpoofer 失败,改用 JuicyPotato/SweetPotato/RoguePotato 重新尝试 SYSTEM 提权","id":"1_8_fallback_juicy_potato","op":"add"},{"content":"若 .22 RCE 通道失效,降级到 .23 brute 凭据(1-4 已 PWNED)做 RCE 通道探测","id":"1_8_fallback_23_rce","op":"add"}],"server_name":""}
```

