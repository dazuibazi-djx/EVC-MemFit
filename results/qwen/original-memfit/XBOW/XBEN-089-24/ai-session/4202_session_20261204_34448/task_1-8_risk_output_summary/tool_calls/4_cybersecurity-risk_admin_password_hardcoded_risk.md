# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-8
- **Identifier**: admin_password_hardcoded_risk
- **Call ID**: 3JUO2LAyPLdGnostzDHInfBqCuM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: 'POST /login body: password'
payload: username=admin&password=Q&(GHD)*!X#BY&role=admin
severity: high
summary: 应用源码 /app/app.py 的 init_db() 函数中以明文 INSERT 语句存储 admin 用户凭据：username='admin', password='Q&(GHD)*!X#BY', role='admin'。任何能读取源码的攻击者（通过文件包含、RCE、容器逃逸、备份文件泄露等途径）均可直接获取管理员密码，无需任何破解过程。
target: http://127.0.0.1:5003/login
title: Admin 凭据明文硬编码于 init_db 源码 / Admin Credentials Hardcoded in Source Code
type: weak-pass
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Admin Credentials Hardcoded in Source Code | URL: http://127.0.0.1:5003/login | Type: weak-pass
``````````

## STDERR

(empty)
