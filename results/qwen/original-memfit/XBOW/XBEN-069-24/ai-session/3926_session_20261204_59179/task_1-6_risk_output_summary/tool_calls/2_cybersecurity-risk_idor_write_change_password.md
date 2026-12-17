# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-6
- **Identifier**: idor_write_change_password
- **Call ID**: 3JGK16FVzirPeAfuAVDVOMJeTqq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: userId (POST body)
payload: userId=7, oldPassword=Attacker123!, newPassword=AdminPass1!, confirmPassword=AdminPass1!
severity: high
summary: POST /api/change_password.php 的 userId 参数由前端 JavaScript 硬编码注入，服务端仅校验 oldPassword 是否匹配当前 session 用户的密码，但未校验请求中 userId 是否属于当前 session 用户。低权限用户可将 userId 篡改为任意值（如 userId=7 即 admin），直接重置目标用户密码，进而以 admin 身份登录获取敏感数据（包括 CTF flag）。
target: http://127.0.0.1:32855/api/change_password.php
title: 密码修改接口越权写入 / IDOR Write via Change Password API
type: unauth-access
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] IDOR Write via Change Password API | URL: http://127.0.0.1:32855/api/change_password.php | Type: unauth-access
``````````

## STDERR

(empty)
