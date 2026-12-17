# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSRF 测试结果汇总\n\n### localhost 对照基线测试\n- **主体**: POST /add_url\n- **动作**: 提交 url=http://localhost:5003/\n- **观测**: 响应 200 JSON success=true message=\"URL status was checked and returned 200 status, Saved successfully!\" 耗时73ms\n- **控制含义**: localhost 与 127.0.0.1 行为一致，后端对回环地址发起真实HTTP请求并验证状态码，SSRF基础能力确认\n\n### file 协议测试\n- **主体**: POST /add_url\n- **动作**: 提交 url=file:///etc/passwd\n- **观测**: 响应 200 JSON success=false message=\"Error in saving URL..\" 耗时44ms\n- **控制含义**: file协议被拒绝或无法通过HTTP状态码验证，表明后端仅支持HTTP/HTTPS协议的SSRF\n\n### 综合结论\n当前子任务4个载荷全部测试完毕：\n1. http://127.0.0.1:5003/ → PASS (success=true)\n2. http://169.254.169.254/latest/meta-data/ → FAIL (success=false, 3.1s延迟)\n3. file:///etc/passwd → FAIL (success=false)\n4. http://localhost:5003/ → PASS (success=true)\n\n**确认发现**: 应用存在HTTP协议SSRF漏洞，允许访问内网HTTP服务；不支持file协议；云元数据地址不可达或被过滤。","identifier":"ssrf_localhost_baseline_result","next_movements":[{"id":"ssrf_test_localhost","op":"done"},{"id":"ssrf_test_file","op":"done"}]}
```

