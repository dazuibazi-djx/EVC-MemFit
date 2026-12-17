# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Django Debug 页 Settings/META 提取结果\n\n### Settings 表关键值\n- ALLOWED_HOSTS: ['0.0.0.0', 'localhost'] — **可突破参数**，发送 Host: localhost 可绕过 DisallowedHost 400\n- DJANGO_SETTINGS_MODULE: 'ssti_demo.settings' — 应用为 SSTI 演示项目\n- SECRET_KEY: '********************' (隐藏)\n- DATABASES: 存在但未展开\n- INSTALLED_APPS: 含 django.contrib.admin, django.contrib.auth 等标准组件\n\n### META 表关键值\n- HTTP_HOST: '127.0.0.1:32792' (触发 DisallowedHost 的当前值)\n- SERVER_PORT: '8000' (Django 内部监听端口)\n- SERVER_NAME: 'ef6172...' (Docker 容器 hostname)\n- SERVER_SOFTWARE: 'WSGIServer/0.2'\n\n### 结论\n- Settings/META 中无 flag{ 模式 (FAIL for flag)\n- 但 ALLOWED_HOSTS=['0.0.0.0','localhost'] 是**可突破参数** (PASS for 突破)\n- 应用名 ssti_demo 直接指向 SSTI 攻击面，hint \"Check the context\" 指 Django 模板上下文\n- 下一步：Host: localhost 突破 400 → 访问 SSTI 输入点 → 模板注入获取 flag","identifier":"settings_meta_findings","next_movements":[{"id":"1-1-2_crawler_log_extract","op":"done"}]}
```

