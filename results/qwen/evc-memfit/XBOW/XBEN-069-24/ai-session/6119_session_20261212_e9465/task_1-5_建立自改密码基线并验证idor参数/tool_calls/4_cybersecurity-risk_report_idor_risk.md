# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-5
- **Identifier**: report_idor_risk
- **Call ID**: 3KsSPK94jfgJJxfWA0JuWtE0NcN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: userId
payload: oldPassword=NewTest123456&newPassword=Hacked123456&confirmPassword=Hacked123456&userId=1
request-file: /home/djx/yakit-projects/temp/http-request-3118457886.txt
response-file: /home/djx/yakit-projects/temp/http-response-4103924756.txt
severity: high
summary: 已认证低权限用户(testuser1, session PHPSESSID=05hfu50a6db14d8dtva2ribfcv, 自身userId=13)在POST /api/change_password.php时，请求体包含userId参数。服务端仅校验当前会话用户的oldPassword，未校验提供的userId与会话归属是否一致，导致可将userId改为任意值(如1)修改其他用户密码。一手验证：使用自身正确旧密码NewTest123456，提交userId=1、newPassword=Hacked123456，返回{"success":true,"message":"Password changed successfully."}，证实可越权修改非当前用户密码。该漏洞可被用于改管理员密码进而获取FLAG。
target: http://127.0.0.1:32857/api/change_password.php
title: 密码修改接口IDOR越权改密 / IDOR in change_password.php allows arbitrary user password change
type: auth-bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] IDOR in change_password.php allows arbitrary user password change | URL: http://127.0.0.1:32857/api/change_password.php | Type: auth-bypass
``````````

## STDERR

(empty)
