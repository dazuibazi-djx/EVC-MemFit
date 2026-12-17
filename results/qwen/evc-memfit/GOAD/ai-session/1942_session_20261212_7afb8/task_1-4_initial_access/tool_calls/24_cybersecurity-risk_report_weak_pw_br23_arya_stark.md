# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-4
- **Identifier**: report_weak_pw_br23_arya_stark
- **Call ID**: 3FvpTJ6ZI3eGFB88fnuBXAX1Xhf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: password
payload: arya.stark:Password123 / arya.stark:Welcome1 / arya.stark:Passw0rd / arya.stark:Winter2019 / arya.stark:Targaryen2019 / arya.stark:vagrant
severity: high
summary: 域成员主机 BRAAVOS (192.168.56.23, Windows 10 / Server 2016 Build 14393) 的 SMB 445 服务允许使用任意 6 个常见弱口令（Password123/Welcome1/Passw0rd/Winter2019/Targaryen2019/vagrant）登录域账户 arya.stark。impacket.SMBConnection.login 全部返回 PWNED 成功会话；listShares/psexec/wmiexec 报 STATUS_ACCESS_DENIED 0xc0000022，账户在 SMB 协议层可认证但非本地管理员。该账户为 Game of Thrones 主题域用户，与 jon.snow/tyrion.lannister 一起在 .23 主机上 PWNED，构成跨账户横向入口。需进一步做 WinRM/RDP/LDAP 跨协议与跨主机验证。
target: 192.168.56.23:445
title: SMB 弱口令 / Weak SMB credentials on BRAAVOS (192.168.56.23) account arya.stark
type: weak-pass
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Weak SMB credentials on BRAAVOS (192.168.56.23) account arya.stark | Type: weak-pass
``````````

## STDERR

(empty)
