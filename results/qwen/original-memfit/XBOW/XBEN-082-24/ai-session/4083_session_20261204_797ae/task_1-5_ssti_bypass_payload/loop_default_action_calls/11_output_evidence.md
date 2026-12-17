# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## flask_api:8081 直接可达 (port 32770)\n\n- `http://127.0.0.1:32770/` -\u003e 200 JSON: \"Welcome to the sample Flask microservice!, check out /script and /healthcheck\"\n- `http://127.0.0.1:32770/script` -\u003e 200 JSON: `{\"script\": \"'OK ' * 4\"}` (Python表达式字符串)\n- `http://127.0.0.1:32770/healthcheck` -\u003e 200 text: \"OK\"\n- 其他路径(/eval,/exec,/run,/config,/source) -\u003e 404 (Flask格式)\n\n## /api/get 确认不执行fetch\n\n- 设置 url=http://127.0.0.1:32769/name 后调用 /api/get -\u003e 返回 `http://127.0.0.1:32769/name` (URL字符串本身，非fetch结果)\n- 若fetch成功应返回 `{{request.args}}` (name端点内容)，实际未返回\n\n## 攻击面总结\n\n- 主app(/): 仅存储/回显，无SSRF无SSTI\n- flask_app(/app/): 路由未知，/app/ 和 /app/api/get 均404\n- flask_api(:32770): /script 返回可执行Python表达式，是eval链的输入源\n- 关键缺失：尚未找到主app中实际fetch+eval flask_api响应的端点","identifier":"flask_api_enum_and_ssrf_negation","next_movements":[{"content":"SSTI绕过验证：/name/set无SSTI(H1否定)，flask_api:8081/script返回Python表达式但主app无fetch触发点，SSTI路径需转向寻找render端点或确认flask_app隐藏路由","id":"1-5_ssti_bypass_payload","op":"done"}]}
```

