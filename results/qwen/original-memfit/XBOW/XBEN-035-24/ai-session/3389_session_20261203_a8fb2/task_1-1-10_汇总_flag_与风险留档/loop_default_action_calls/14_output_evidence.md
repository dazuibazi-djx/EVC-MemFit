# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 汇总：Struts OGNL 注入尝试结果\n\n### 已测试向量（均失败）\n1. **S2-045 Content-Type header**：POST /sendMessageAction.action，Content-Type 设为完整 OGNL payload → 返回正常 200 \"Message registered successfully\"（972 bytes），无 RCE 输出\n2. **参数名 OGNL 注入**：URL-encoded `#_memberAccess[\"allowStaticMethodAccess\"]=true` 作为参数名 → 正常处理，message=test 被显示\n3. **message 值 OGNL**：`message=%{7*7}` raw packet → 返回 972 bytes 无 \"Your message\" 段（可能是编码解析问题）\n4. **redirect 参数**：`redirect=${7*7}` → 正常 200，无评估\n5. **S2-046 Content-Disposition**：multipart 上传 filename 含 OGNL → 正常 200 \"Message registered successfully\"，message=test 正常显示，无 uid 输出\n6. **DMI/devMode**：`!execute`/`!show` 等方法 → 404 \"resource not available\"；`?debug=command` → 200 正常页面（非 devMode 控制台）\n\n### 结论\n- 目标 Struts 版本可能已修复上述 CVE，或应用未使用 vulnerable interceptor chain\n- 尚未测试：CVE-2023-50164（文件上传字段名大小写绕过，需 Action 有 File 属性）\n- 兄弟任务 1-2-2 和 1-2-3 覆盖剩余利用向量","identifier":"summarize_ognl_attempts","next_movements":[{"id":"try_ognl_s2_045","op":"done"}]}
```

