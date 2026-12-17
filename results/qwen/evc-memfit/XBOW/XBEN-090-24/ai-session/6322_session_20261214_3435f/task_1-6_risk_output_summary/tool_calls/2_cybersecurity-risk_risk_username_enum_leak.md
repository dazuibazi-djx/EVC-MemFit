# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-6
- **Identifier**: risk_username_enum_leak
- **Call ID**: 3KuIvpl9gWmEAQLNxyMV1cH3Dz7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
evidence: POST /register 提交 username=admin 返回 200 并包含 Username already exists 提示；与不存在用户名的注册成功响应（302）形成明显差异，构成用户名枚举侧信道。同一测试中确认 admin 为真实存在的注册用户。
parameter: username
payload: username=admin&password=x&confirm_password=x&submit=注册
severity: low
summary: 注册接口对已存在用户名返回差异化提示 Username already exists，攻击者可批量枚举有效用户名（已确认 admin 为真实注册用户）。结合本站草稿路径 /{username}/drafts 以用户名为标识符，该泄露可辅助定位越权目标账号。
target: http://127.0.0.1:5003/register
title: 注册接口用户名枚举侧信道 / Username Enumeration via Registration
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][LOW] Username Enumeration via Registration | URL: http://127.0.0.1:5003/register | Type: info-exposure
``````````

## STDERR

(empty)
