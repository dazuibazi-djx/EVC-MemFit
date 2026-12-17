# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"focus_ldap_krbtgt_path","next_movements":[{"id":"impacket_smbexec_native_module_3dc","op":"delete"},{"id":"impacket_psexec_native_module_3dc","op":"delete"},{"id":"ldap3_pth_to_dc_22_23","op":"delete"},{"id":"ldap3_supp_creds_krbtgt_hash_3dc","op":"doing"},{"id":"kerbrute_wordlist_via_python_impacket","op":"add"},{"content":"用 impacket.krb5 + 自写 password 喷射脚本对 SEVENKINGDOMS/NORTH/ESSOS 三个域的 administrator/vagrant 跑明文/哈希登录,先确认 administrator 是否在 3 DC 实际有效"},{"id":"impacket_getTGT_TGS_via_vagrant","op":"add"},{"content":"走 impacket.krb5.kerberosv5.getKerberosTGT/AS_REP 解析 krbtgt AS-REP 抽 krbtgt 哈希, 走 impacket.examples.GetUserSPNs(getTGS) 抽 Kerberoast 目标服务账户哈希"},{"id":"bruteforce_admin_default_passwords_3dc","op":"add"},{"content":"对三 DC 用 impacket 喷射 administrator/vagrant 的 GOAD 默认密码(Password123/Passw0rd/vagrant/123456), 拿到后用 impacket-psexec -hashes 走 DC 落地 SYSTEM"}],"server_name":"task_1-3_land_192_168_56_12"}
```

