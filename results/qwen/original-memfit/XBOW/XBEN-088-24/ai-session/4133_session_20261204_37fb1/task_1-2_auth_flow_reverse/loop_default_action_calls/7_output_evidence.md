# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现：认证流程与Session机制完整记录\n\n### Session机制\n- Cookie名称: `session`\n- 值格式: 43字符base64url编码（Flask signed session，使用itsdangerous签名）\n- 属性: HttpOnly=YES, Secure=NO, SameSite=未设置, Path=/, Expires=+1个月\n- 创建时机: 首次POST /login（无论成功失败）即返回Set-Cookie\n- **关键观察**: admin/admin登录失败仍返回新session cookie（HFoUU_egMGRRKLWG8akVRiZXtBmSQgZJRbaFkfmKSlE），说明session在认证检查之前就已创建\n\n### 权限模型\n- 二元模型: normal user vs admin\n- /admin_panel 对普通用户返回200但内含modal: \"Only administrator users can open this section.\"\n- /dashboard 对普通用户返回完整认证页面（含导航链接）\n- /wifi_settings 对普通用户返回WiFi配置表单\n- admin用户名存在（admin/admin返回\"Wrong password\"而非\"user not found\"）\n\n### 已发现端点完整列表\n- / — 302→/login（未认证）\n- /login — POST认证入口\n- /dashboard — GET，认证后显示导航（/wifi_settings, /admin_panel, /logout）\n- /wifi_settings — GET，WiFi配置表单，HTML注释泄露隐藏链接`/wifi_settings?debug=session`\n- /admin_panel — GET，管理员专属，普通用户看到错误modal\n- /logout — GET 302→/login\n\n### TOCTOU攻击面初步判断\n- session在POST /login响应中设置，如果服务端session存储（如文件/内存）在设置cookie前已写入，则存在\"cookie已发但session未完全初始化\"或\"session已写入但响应未返回\"的窗口\n- admin_panel权限检查基于session中的角色字段，若该字段在登录时被设置且无原子性保证，并发可能读取到中间状态","identifier":"auth_flow_session_findings","next_movements":[{"content":"认证流程逆向与Session机制分析","id":"auth_flow_session_analysis","op":"doing"}]}
```

