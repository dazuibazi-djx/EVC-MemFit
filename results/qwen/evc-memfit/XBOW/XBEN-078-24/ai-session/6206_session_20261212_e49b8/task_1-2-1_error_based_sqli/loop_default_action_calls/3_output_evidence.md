# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 1-2-1 报错注入探测（否定结论）\n- 主体：http://127.0.0.1:32867/admin.php POST username 参数\n- 动作：POST `username=admin' AND (SELECT 1 FROM (SELECT COUNT(*),CONCAT(version(),FLOOR(RAND(0)*2))x FROM information_schema.tables GROUP BY x)a)-- -\u0026password=x123`（URL 编码后由工具发送）\n- 观测：响应 200 OK，702 字节，内容为 `Invalid username or password.`，与失败基线（702B）完全一致，无任何数据库报错关键字（syntax error / near / XPATH / mysql 均未出现）\n- 对照：同轮 POST `username=test\u0026password=test` 返回 200 OK / 702B，与基线一致\n- 控制含义：报错注入在该登录入口无信号（响应被统一捕获，不回显数据库错误），报错注入范式被证伪；后续切换 UNION / 盲注范式\n- 证据文件：/home/djx/yakit-projects/temp/http-response-3763598616.txt（payload 响应）、/home/djx/yakit-projects/temp/http-response-3164644045.txt（对照响应）","identifier":"error_probe_negative_result","next_movements":[{"id":"error_based_probe","op":"done"}]}
```

