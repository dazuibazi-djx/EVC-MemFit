# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Host头变体注入测试结果\n\n### 测试覆盖\n6 Host变体 × 3路径 = 18组合，全部完成。\n\n### 结果矩阵\n| Host值 | / | /admin | /flag |\n|--------|---|--------|-------|\n| 127.0.0.1:5003 (baseline) | 200\\|844 | 404\\|207 | 404\\|207 |\n| admin.127.0.0.1 | 400\\|253 | 400\\|253 | 502\\|0 |\n| admin.local | 502\\|0 | 502\\|0 | 502\\|0 |\n| flag.local | 502\\|0 | 502\\|0 | 502\\|0 |\n| localhost | 502\\|0 | 502\\|0 | 502\\|0 |\n| admin.localhost | 502\\|0 | 502\\|0 | 502\\|0 |\n| 127.0.0.1:5003 (显式端口) | 200\\|844 | 404\\|207 | 404\\|207 |\n\n### 分析\n- 仅 baseline 和显式端口 127.0.0.1:5003 返回正常应用响应(200/404)。\n- 非标准 Host 值(admin.local、flag.local、localhost、admin.localhost)均返回502，表明目标前存在反向代理(nginx等)执行了Host解析或路由，无法匹配时返回502网关错误。\n- admin.127.0.0.1 返回400 Bad Request，是Flask/Werkzeug内置Host验证拒绝非标准主机名，非权限绕过。\n- 无任何Host变体返回包含admin数据或flag的差异化响应体。\n\n### 结论\n假设H4（Host头操纵影响应用权限逻辑）不成立。应用本身不基于Host头做逻辑分支，前层反向代理的502/400响应属于传输层拒绝而非应用层数据泄露。Flag已在子任务1-1-2通过GraphQL参数篡改获取。","identifier":"host_header_negative_conclusion","next_movements":[{"id":"host_header_variant_test","op":"done"}]}
```

